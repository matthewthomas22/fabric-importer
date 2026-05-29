-- Table: prominent.t_invoice

-- DROP TABLE IF EXISTS prominent.t_invoice;

CREATE TABLE IF NOT EXISTS prominent.t_invoice
(
    id integer NOT NULL DEFAULT nextval('prominent.next_inv'::regclass),
    fab_vendor character varying COLLATE pg_catalog."default",
    fab_inv_no character varying COLLATE pg_catalog."default",
    pr character varying COLLATE pg_catalog."default",
    fab_inv_po character varying COLLATE pg_catalog."default",
    etd date,
    eta date,
    fab_received date,
    remark character varying COLLATE pg_catalog."default",
    input_date timestamp without time zone DEFAULT now(),
    CONSTRAINT pk_inv_fab PRIMARY KEY (id)
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS prominent.t_invoice
    OWNER to postgres;