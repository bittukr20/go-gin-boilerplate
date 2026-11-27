package testutil

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	server "github.com/bittukr20/go-gin-boilerplate/app"
	"github.com/bittukr20/go-gin-boilerplate/app/config"
	"github.com/bittukr20/go-gin-boilerplate/app/db"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	TS           *httptest.Server
	testDB       *sql.DB
	baseDir      string
	teardownFile string
)

func init() {
	_, filename, _, _ := runtime.Caller(0)
	baseDir = filepath.Dir(filepath.Dir(filepath.Dir(filename)))
}

func InitServer() {
	InitServerWithSeedFiles("seed.sql", "teardown.sql")
}

func InitServerWithSeedFiles(seedFileName, teardownFileName string) {
	envPath := filepath.Join(baseDir, ".test.env")
	if err := godotenv.Overload(envPath); err != nil {
		log.Fatalf("failed to load .test.env: %v", err)
	}

	config.LoadConfig()
	logger.InitLogger()

	testDB = connectRawDB()
	assertIsTestDatabase()
	assertMigrationsAreLatest()
	teardownFile = teardownFileName
	// Run teardown before seed to clean up stale data from previously killed runs
	executeSQLFile(filepath.Join(baseDir, "testdata", teardownFileName), "teardown")
	executeSQLFile(filepath.Join(baseDir, "testdata", seedFileName), "seed")

	db.GetAppDB()
	app := server.Initialize()
	TS = httptest.NewServer(app.Router)
}

func TeardownServer() {
	executeSQLFile(filepath.Join(baseDir, "testdata", teardownFile), "teardown")
	if testDB != nil {
		testDB.Close()
	}
	if TS != nil {
		TS.Close()
	}
}

func connectRawDB() *sql.DB {
	cfg := config.GetConfig()
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB_HOST, cfg.DB_PORT, cfg.DB_USER, cfg.DB_PASSWORD, cfg.DB_NAME,
	)
	rawDB, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect test DB: %v", err)
	}
	if err := rawDB.Ping(); err != nil {
		log.Fatalf("failed to ping test DB: %v", err)
	}
	return rawDB
}

// assertIsTestDatabase stops the run unless the database is named "test" or ends with "_test".
func assertIsTestDatabase() {
	var name string
	if err := testDB.QueryRow("SELECT current_database()").Scan(&name); err != nil {
		log.Fatalf("failed to read the database name: %v", err)
	}
	if name != "test" && !strings.HasSuffix(name, "_test") {
		log.Fatalf("e2e tests refuse to run on database %q: its name must be \"test\" or end with \"_test\"", name)
	}
}

// assertMigrationsAreLatest stops the run when the test database is behind the migrations folder.
// The tests never change the schema: run `make migrate-test` first.
func assertMigrationsAreLatest() {
	files, err := filepath.Glob(filepath.Join(baseDir, "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		log.Fatalf("cannot find the migration files: %v", err)
	}
	sort.Strings(files)
	latestFile := filepath.Base(files[len(files)-1])
	latestVersion := strings.SplitN(latestFile, "_", 2)[0]

	var currentVersion string
	var dirty bool
	row := testDB.QueryRow("SELECT version::text, dirty FROM schema_migrations")
	if err := row.Scan(&currentVersion, &dirty); err != nil {
		log.Fatalf("the test database has no migrations applied (%v). Run: make migrate-test", err)
	}
	if dirty || currentVersion != latestVersion {
		log.Fatalf("the test database is on migration %s (dirty: %t) but the latest is %s. Run: make migrate-test",
			currentVersion, dirty, latestVersion)
	}
}

func executeSQLFile(filePath, label string) {
	script, err := os.ReadFile(filePath)
	if err != nil {
		if label == "teardown" {
			log.Printf("warning: failed to read %s: %v", filePath, err)
			return
		}
		log.Fatalf("failed to read %s: %v", filePath, err)
	}
	if _, err := testDB.Exec(string(script)); err != nil {
		if label == "teardown" {
			log.Printf("warning: failed to %s data: %v", label, err)
			return
		}
		log.Fatalf("failed to %s data: %v", label, err)
	}
	log.Printf("e2e: %s completed (%s)", label, filepath.Base(filePath))
}

// RequestJSON sends a request to the test server and returns the response with its parsed JSON object body.
// body may be nil (GET, DELETE). The parsed body is nil when the response has no body (for example a 204).
func RequestJSON(t *testing.T, method string, path string, body interface{}) (*http.Response, map[string]interface{}) {
	t.Helper()

	var requestBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		require.NoError(t, err)
		requestBody = bytes.NewReader(jsonBody)
	}
	request, err := http.NewRequest(method, TS.URL+path, requestBody)
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(request)
	require.NoError(t, err)

	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var result map[string]interface{}
	if len(respBody) > 0 {
		require.NoError(t, json.Unmarshal(respBody, &result))
	}
	return resp, result
}

func PostJSON(t *testing.T, path string, body interface{}) (*http.Response, map[string]interface{}) {
	t.Helper()
	return RequestJSON(t, http.MethodPost, path, body)
}

func PatchJSON(t *testing.T, path string, body interface{}) (*http.Response, map[string]interface{}) {
	t.Helper()
	return RequestJSON(t, http.MethodPatch, path, body)
}

func GetJSON(t *testing.T, path string) (*http.Response, map[string]interface{}) {
	t.Helper()
	return RequestJSON(t, http.MethodGet, path, nil)
}

func DeleteJSON(t *testing.T, path string) (*http.Response, map[string]interface{}) {
	t.Helper()
	return RequestJSON(t, http.MethodDelete, path, nil)
}

// QueryString runs a query that returns one text column and one row, and returns the value.
func QueryString(t *testing.T, query string, args ...interface{}) string {
	t.Helper()
	var value string
	require.NoError(t, testDB.QueryRow(query, args...).Scan(&value))
	return value
}

func ExecSQL(t *testing.T, query string, args ...interface{}) {
	t.Helper()
	_, err := testDB.Exec(query, args...)
	require.NoError(t, err)
}

func PostJSONArray(t *testing.T, path string, body interface{}) (*http.Response, []interface{}) {
	t.Helper()

	jsonBody, err := json.Marshal(body)
	require.NoError(t, err)

	resp, err := http.Post(TS.URL+path, "application/json", bytes.NewReader(jsonBody))
	require.NoError(t, err)

	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var result []interface{}
	if len(respBody) > 0 {
		err = json.Unmarshal(respBody, &result)
		require.NoError(t, err)
	}

	return resp, result
}

func LoadMockJSONArray(t *testing.T, path string) []interface{} {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "failed to read mock file: %s", path)

	var result []interface{}
	err = json.Unmarshal(data, &result)
	require.NoError(t, err, "failed to parse mock file: %s", path)

	return result
}

func AssertJSONArrayEqual(t *testing.T, expected, actual []interface{}) {
	t.Helper()

	if expected == nil {
		expected = []interface{}{}
	}
	if actual == nil {
		actual = []interface{}{}
	}

	sortJSONArrays(expected)
	sortJSONArrays(actual)

	expectedJSON, _ := json.MarshalIndent(expected, "", "  ")
	actualJSON, _ := json.MarshalIndent(actual, "", "  ")

	assert.JSONEq(t, string(expectedJSON), string(actualJSON))
}

func LoadMockJSON(t *testing.T, path string) map[string]interface{} {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "failed to read mock file: %s", path)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	require.NoError(t, err, "failed to parse mock file: %s", path)

	return result
}

func AssertJSONEqual(t *testing.T, expected, actual map[string]interface{}) {
	t.Helper()

	sortJSONArrays(expected)
	sortJSONArrays(actual)

	expectedJSON, _ := json.MarshalIndent(expected, "", "  ")
	actualJSON, _ := json.MarshalIndent(actual, "", "  ")

	assert.JSONEq(t, string(expectedJSON), string(actualJSON))
}

// AssertJSONEqualIgnoringKeys compares two JSON maps after recursively removing specified keys.
// Useful when response contains dynamic fields like timestamps.
func AssertJSONEqualIgnoringKeys(t *testing.T, expected, actual map[string]interface{}, ignoreKeys []string) {
	t.Helper()

	stripKeys(expected, ignoreKeys)
	stripKeys(actual, ignoreKeys)

	AssertJSONEqual(t, expected, actual)
}

// stripKeys recursively removes specified keys from a JSON structure.
func stripKeys(v interface{}, keys []string) {
	keySet := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		keySet[k] = struct{}{}
	}
	stripKeysRecursive(v, keySet)
}

func stripKeysRecursive(v interface{}, keySet map[string]struct{}) {
	switch val := v.(type) {
	case map[string]interface{}:
		for k := range val {
			if _, ok := keySet[k]; ok {
				delete(val, k)
			} else {
				stripKeysRecursive(val[k], keySet)
			}
		}
	case []interface{}:
		for _, child := range val {
			stripKeysRecursive(child, keySet)
		}
	}
}

// sortJSONArrays recursively sorts all arrays in a JSON structure by their
// JSON-serialized form. This ensures order-independent comparison of arrays
// whose elements may arrive in non-deterministic order (e.g. parallel promotion evaluation).
func sortJSONArrays(v interface{}) {
	switch val := v.(type) {
	case map[string]interface{}:
		for _, child := range val {
			sortJSONArrays(child)
		}
	case []interface{}:
		for _, child := range val {
			sortJSONArrays(child)
		}
		sort.Slice(val, func(i, j int) bool {
			a, _ := json.Marshal(val[i])
			b, _ := json.Marshal(val[j])
			return string(a) < string(b)
		})
	}
}
