\set ON_ERROR_STOP on
SELECT version();
BEGIN;
CREATE TEMP TABLE sample_stock (
  tenant_id text NOT NULL,
  sku text NOT NULL,
  quantity integer NOT NULL CHECK (quantity >= 0),
  revision integer NOT NULL,
  PRIMARY KEY (tenant_id, sku)
);
DO $$
BEGIN
  BEGIN
    INSERT INTO sample_stock VALUES ('demo','A',10,1), ('demo','A',20,2)
    ON CONFLICT (tenant_id,sku) DO UPDATE
    SET quantity=EXCLUDED.quantity, revision=EXCLUDED.revision;
    RAISE EXCEPTION 'duplicate input unexpectedly succeeded';
  EXCEPTION WHEN cardinality_violation THEN
    RAISE NOTICE 'PASS: duplicate input raises SQLSTATE 21000';
  END;
  IF (SELECT count(*) FROM sample_stock) <> 0 THEN
    RAISE EXCEPTION 'failed statement left rows';
  END IF;
END $$;
INSERT INTO sample_stock VALUES ('demo','A',20,2)
ON CONFLICT (tenant_id,sku) DO UPDATE SET quantity=EXCLUDED.quantity, revision=EXCLUDED.revision;
INSERT INTO sample_stock VALUES ('demo','A',10,1)
ON CONFLICT (tenant_id,sku) DO UPDATE SET quantity=EXCLUDED.quantity, revision=EXCLUDED.revision;
DO $$ BEGIN
  IF (SELECT quantity FROM sample_stock WHERE sku='A') <> 10 THEN
    RAISE EXCEPTION 'unexpected unguarded result';
  END IF;
  RAISE NOTICE 'PASS: separate statements can overwrite with older revision';
END $$;
TRUNCATE sample_stock;
INSERT INTO sample_stock VALUES ('demo','A',20,2);
INSERT INTO sample_stock VALUES ('demo','A',10,1)
ON CONFLICT (tenant_id,sku) DO UPDATE SET quantity=EXCLUDED.quantity, revision=EXCLUDED.revision
WHERE sample_stock.revision < EXCLUDED.revision;
DO $$ BEGIN
  IF (SELECT quantity FROM sample_stock WHERE sku='A') <> 20 THEN
    RAISE EXCEPTION 'revision guard failed';
  END IF;
  RAISE NOTICE 'PASS: revision guard keeps newer value';
  BEGIN
    INSERT INTO sample_stock VALUES ('demo','B',30,1);
    INSERT INTO sample_stock VALUES ('demo','C',-1,1);
  EXCEPTION WHEN check_violation THEN NULL;
  END;
  IF EXISTS (SELECT 1 FROM sample_stock WHERE sku IN ('B','C')) THEN
    RAISE EXCEPTION 'subtransaction rollback failed';
  END IF;
  RAISE NOTICE 'PASS: failed group rolls back prior write in subtransaction';
END $$;
ROLLBACK;
