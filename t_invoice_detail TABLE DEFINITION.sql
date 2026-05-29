-- Table: prominent.t_invoice_detail

-- DROP TABLE IF EXISTS prominent.t_invoice_detail;

CREATE TABLE IF NOT EXISTS prominent.t_invoice_detail
(
    id integer NOT NULL DEFAULT nextval('prominent.next_inv_dtl'::regclass),
    id_inv integer,
    zroh character varying COLLATE pg_catalog."default",
    fab_content_inv character varying COLLATE pg_catalog."default",
    micro_count character varying COLLATE pg_catalog."default",
    fab_price numeric(10,2),
    fab_qty_inv numeric(10,2),
    fab_qty_received numeric(10,2),
    remark character varying COLLATE pg_catalog."default",
    auto_test_val numeric(10,2),
    fab_inv_po character varying COLLATE pg_catalog."default",
    remark_test character varying COLLATE pg_catalog."default",
    CONSTRAINT pk_inv_fab_dtl PRIMARY KEY (id),
    CONSTRAINT fk_inv_fab FOREIGN KEY (id_inv)
        REFERENCES prominent.t_invoice (id) MATCH SIMPLE
        ON UPDATE CASCADE
        ON DELETE CASCADE
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS prominent.t_invoice_detail
    OWNER to postgres;
-- Index: fki_inv_fab

-- DROP INDEX IF EXISTS prominent.fki_inv_fab;

CREATE INDEX IF NOT EXISTS fki_inv_fab
    ON prominent.t_invoice_detail USING btree
    (id_inv ASC NULLS LAST)
    TABLESPACE pg_default;