-- Every row is a fault: the object, then what is wrong with it.
SELECT c.conrelid::regclass || '.' || c.conname AS object,
    'foreign key without an index on its columns' AS fault
FROM pg_constraint AS c
WHERE c.contype = 'f'
    AND c.connamespace = 'public'::regnamespace
    AND NOT EXISTS (
        SELECT FROM pg_index AS i
        WHERE i.indrelid = c.conrelid
            AND i.indpred IS NULL
            AND (i.indkey::smallint[])[0:cardinality(c.conkey) - 1] @> c.conkey
    )
UNION ALL
SELECT a.attrelid::regclass || '.' || a.attname,
    'type ' || format_type(a.atttypid, a.atttypmod) || coalesce(', default ' || pg_get_expr(d.adbin, d.adrelid), '')
FROM pg_attribute AS a
JOIN pg_class AS r ON r.oid = a.attrelid
LEFT JOIN pg_attrdef AS d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
WHERE r.relnamespace = 'public'::regnamespace
    AND r.relkind IN ('r', 'p')
    AND r.relname <> 'goose_db_version'
    AND a.attnum > 0
    AND NOT a.attisdropped
    AND (
        a.atttypid IN ('timestamp'::regtype, 'timetz'::regtype, 'money'::regtype, 'json'::regtype, 'bpchar'::regtype)
        OR (a.atttypid = 'varchar'::regtype AND a.atttypmod > 0)
        OR pg_get_expr(d.adbin, d.adrelid) LIKE 'nextval(%'
    )
ORDER BY object;
