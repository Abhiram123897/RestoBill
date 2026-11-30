-- Table status is now derived from orders (see docs/business-rules.md).
-- Only the reserved/disabled flags are stored.
ALTER TABLE restaurant_tables ADD COLUMN is_reserved BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE restaurant_tables ADD COLUMN is_disabled BOOLEAN NOT NULL DEFAULT false;

UPDATE restaurant_tables SET is_reserved = true WHERE status = 'reserved';

ALTER TABLE restaurant_tables DROP COLUMN status;

-- The derived status looks up live orders per table.
CREATE INDEX idx_orders_table_status ON orders (table_id, status);
