DROP INDEX IF EXISTS idx_orders_table_status;

ALTER TABLE restaurant_tables ADD COLUMN status VARCHAR(20) DEFAULT 'available' CHECK (status IN ('available', 'occupied', 'reserved'));

UPDATE restaurant_tables SET status = 'reserved' WHERE is_reserved;
UPDATE restaurant_tables t SET status = 'occupied'
WHERE EXISTS (SELECT 1 FROM orders o WHERE o.table_id = t.id AND o.status IN ('open', 'served', 'billed'));

ALTER TABLE restaurant_tables DROP COLUMN is_reserved;
-- is_disabled cannot be represented in the old schema and is dropped.
ALTER TABLE restaurant_tables DROP COLUMN is_disabled;
