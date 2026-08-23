INSERT INTO users(id,community_id,display_name,reputation,created_at) VALUES ('u-alice','c-shanghai','Alice',50,now()),('u-bob','c-shanghai','Bob',75,now()) ON CONFLICT DO NOTHING;
