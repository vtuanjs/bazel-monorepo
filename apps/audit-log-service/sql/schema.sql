--
-- PostgreSQL database dump
--

-- Dumped from database version 18.4 (Debian 18.4-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: public; Type: SCHEMA; Schema: -; Owner: pg_database_owner
--

CREATE SCHEMA public;


ALTER SCHEMA public OWNER TO pg_database_owner;

--
-- Name: SCHEMA public; Type: COMMENT; Schema: -; Owner: pg_database_owner
--

COMMENT ON SCHEMA public IS 'standard public schema';


SET default_tablespace = '';

--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
)
PARTITION BY RANGE (requested_at);


ALTER TABLE public.audit_logs OWNER TO postgres;

SET default_table_access_method = heap;

--
-- Name: audit_logs_default; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_default (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_default OWNER TO postgres;

--
-- Name: audit_logs_p20260301; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260301 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260301 OWNER TO postgres;

--
-- Name: audit_logs_p20260401; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260401 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260401 OWNER TO postgres;

--
-- Name: audit_logs_p20260501; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260501 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260501 OWNER TO postgres;

--
-- Name: audit_logs_p20260601; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260601 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260601 OWNER TO postgres;

--
-- Name: audit_logs_p20260701; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260701 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260701 OWNER TO postgres;

--
-- Name: audit_logs_p20260801; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260801 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260801 OWNER TO postgres;

--
-- Name: audit_logs_p20260901; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.audit_logs_p20260901 (
    id text CONSTRAINT audit_logs_id_not_null1 NOT NULL,
    trace_id text DEFAULT ''::text CONSTRAINT audit_logs_trace_id_not_null1 NOT NULL,
    url text DEFAULT ''::text CONSTRAINT audit_logs_url_not_null1 NOT NULL,
    header jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_header_not_null1 NOT NULL,
    request jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_request_not_null1 NOT NULL,
    response jsonb DEFAULT '{}'::jsonb CONSTRAINT audit_logs_response_not_null1 NOT NULL,
    status text DEFAULT ''::text CONSTRAINT audit_logs_status_not_null1 NOT NULL,
    err text DEFAULT ''::text CONSTRAINT audit_logs_err_not_null1 NOT NULL,
    requested_at timestamp with time zone CONSTRAINT audit_logs_requested_at_not_null1 NOT NULL,
    responded_at timestamp with time zone CONSTRAINT audit_logs_responded_at_not_null1 NOT NULL,
    duration bigint DEFAULT 0 CONSTRAINT audit_logs_duration_not_null1 NOT NULL,
    org_id text DEFAULT ''::text CONSTRAINT audit_logs_org_id_not_null1 NOT NULL,
    user_id text,
    source text DEFAULT ''::text CONSTRAINT audit_logs_source_not_null1 NOT NULL
);


ALTER TABLE public.audit_logs_p20260901 OWNER TO postgres;

--
-- Name: goose_db_version; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.goose_db_version (
    id integer NOT NULL,
    version_id bigint NOT NULL,
    is_applied boolean NOT NULL,
    tstamp timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.goose_db_version OWNER TO postgres;

--
-- Name: goose_db_version_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

ALTER TABLE public.goose_db_version ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.goose_db_version_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: audit_logs_default; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_default DEFAULT;


--
-- Name: audit_logs_p20260301; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260301 FOR VALUES FROM ('2026-03-01 00:00:00+00') TO ('2026-04-01 00:00:00+00');


--
-- Name: audit_logs_p20260401; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260401 FOR VALUES FROM ('2026-04-01 00:00:00+00') TO ('2026-05-01 00:00:00+00');


--
-- Name: audit_logs_p20260501; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260501 FOR VALUES FROM ('2026-05-01 00:00:00+00') TO ('2026-06-01 00:00:00+00');


--
-- Name: audit_logs_p20260601; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260601 FOR VALUES FROM ('2026-06-01 00:00:00+00') TO ('2026-07-01 00:00:00+00');


--
-- Name: audit_logs_p20260701; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260701 FOR VALUES FROM ('2026-07-01 00:00:00+00') TO ('2026-08-01 00:00:00+00');


--
-- Name: audit_logs_p20260801; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260801 FOR VALUES FROM ('2026-08-01 00:00:00+00') TO ('2026-09-01 00:00:00+00');


--
-- Name: audit_logs_p20260901; Type: TABLE ATTACH; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs ATTACH PARTITION public.audit_logs_p20260901 FOR VALUES FROM ('2026-09-01 00:00:00+00') TO ('2026-10-01 00:00:00+00');


--
-- Name: audit_logs audit_logs_pkey1; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey1 PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_default audit_logs_default_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_default
    ADD CONSTRAINT audit_logs_default_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260301 audit_logs_p20260301_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260301
    ADD CONSTRAINT audit_logs_p20260301_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260401 audit_logs_p20260401_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260401
    ADD CONSTRAINT audit_logs_p20260401_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260501 audit_logs_p20260501_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260501
    ADD CONSTRAINT audit_logs_p20260501_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260601 audit_logs_p20260601_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260601
    ADD CONSTRAINT audit_logs_p20260601_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260701 audit_logs_p20260701_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260701
    ADD CONSTRAINT audit_logs_p20260701_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260801 audit_logs_p20260801_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260801
    ADD CONSTRAINT audit_logs_p20260801_pkey PRIMARY KEY (id, requested_at);


--
-- Name: audit_logs_p20260901 audit_logs_p20260901_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.audit_logs_p20260901
    ADD CONSTRAINT audit_logs_p20260901_pkey PRIMARY KEY (id, requested_at);


--
-- Name: goose_db_version goose_db_version_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.goose_db_version
    ADD CONSTRAINT goose_db_version_pkey PRIMARY KEY (id);


--
-- Name: audit_logs_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_user_id_idx ON ONLY public.audit_logs USING btree (user_id);


--
-- Name: audit_logs_default_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_default_user_id_idx ON public.audit_logs_default USING btree (user_id);


--
-- Name: audit_logs_p20260301_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260301_user_id_idx ON public.audit_logs_p20260301 USING btree (user_id);


--
-- Name: audit_logs_p20260401_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260401_user_id_idx ON public.audit_logs_p20260401 USING btree (user_id);


--
-- Name: audit_logs_p20260501_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260501_user_id_idx ON public.audit_logs_p20260501 USING btree (user_id);


--
-- Name: audit_logs_p20260601_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260601_user_id_idx ON public.audit_logs_p20260601 USING btree (user_id);


--
-- Name: audit_logs_p20260701_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260701_user_id_idx ON public.audit_logs_p20260701 USING btree (user_id);


--
-- Name: audit_logs_p20260801_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260801_user_id_idx ON public.audit_logs_p20260801 USING btree (user_id);


--
-- Name: audit_logs_p20260901_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX audit_logs_p20260901_user_id_idx ON public.audit_logs_p20260901 USING btree (user_id);


--
-- Name: audit_logs_default_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_default_pkey;


--
-- Name: audit_logs_default_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_default_user_id_idx;


--
-- Name: audit_logs_p20260301_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260301_pkey;


--
-- Name: audit_logs_p20260301_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260301_user_id_idx;


--
-- Name: audit_logs_p20260401_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260401_pkey;


--
-- Name: audit_logs_p20260401_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260401_user_id_idx;


--
-- Name: audit_logs_p20260501_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260501_pkey;


--
-- Name: audit_logs_p20260501_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260501_user_id_idx;


--
-- Name: audit_logs_p20260601_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260601_pkey;


--
-- Name: audit_logs_p20260601_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260601_user_id_idx;


--
-- Name: audit_logs_p20260701_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260701_pkey;


--
-- Name: audit_logs_p20260701_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260701_user_id_idx;


--
-- Name: audit_logs_p20260801_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260801_pkey;


--
-- Name: audit_logs_p20260801_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260801_user_id_idx;


--
-- Name: audit_logs_p20260901_pkey; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_pkey1 ATTACH PARTITION public.audit_logs_p20260901_pkey;


--
-- Name: audit_logs_p20260901_user_id_idx; Type: INDEX ATTACH; Schema: public; Owner: postgres
--

ALTER INDEX public.audit_logs_user_id_idx ATTACH PARTITION public.audit_logs_p20260901_user_id_idx;


--
-- Name: audit_logs; Type: ROW SECURITY; Schema: public; Owner: postgres
--

ALTER TABLE public.audit_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: audit_logs org_isolation; Type: POLICY; Schema: public; Owner: postgres
--

CREATE POLICY org_isolation ON public.audit_logs USING (((current_setting('app.current_org_id'::text, true) IS NULL) OR (current_setting('app.current_org_id'::text, true) = ''::text) OR (org_id = current_setting('app.current_org_id'::text, true))));


--
-- PostgreSQL database dump complete
--

