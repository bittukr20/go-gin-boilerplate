BEGIN;
INSERT INTO "user" (id, full_name, phone_number)
VALUES ('a0000001-0000-0000-0000-000000000001', 'Seeded User Existing', '{"country_code":"+91","number":"9876543210"}')
ON CONFLICT (id) DO NOTHING;
COMMIT;
