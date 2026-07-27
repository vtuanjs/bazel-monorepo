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


--
-- Name: adjust_reason; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.adjust_reason AS ENUM (
    'GOODS_NOT_FOUND',
    'SERIOUS_DAMAGE',
    'DATA_ENTRY_ERROR',
    'LIQUIDATION',
    'OTHER'
);


ALTER TYPE public.adjust_reason OWNER TO postgres;

--
-- Name: checking_status; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.checking_status AS ENUM (
    'DRAFT',
    'CHECKING',
    'APPROVED',
    'REJECTED'
);


ALTER TYPE public.checking_status OWNER TO postgres;

--
-- Name: custom_field_entity; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.custom_field_entity AS ENUM (
    'ReceiptNote',
    'PutAwayNote',
    'Picklist',
    'DeliveryNote',
    'Partner',
    'Driver',
    'Truck',
    'Order',
    'Shipment',
    'SubOrder'
);


ALTER TYPE public.custom_field_entity OWNER TO postgres;

--
-- Name: custom_field_mapping_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.custom_field_mapping_type AS ENUM (
    'FIELD',
    'SIGNATURE'
);


ALTER TYPE public.custom_field_mapping_type OWNER TO postgres;

--
-- Name: custom_field_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.custom_field_type AS ENUM (
    'TEXT',
    'NUMBER',
    'SELECT',
    'DATE',
    'TIME',
    'DATE_TIME',
    'DATE_RANGE_PICKER',
    'RANGE_PICKER',
    'CHECKBOX',
    'RADIO',
    'ATTACHMENT',
    'ADDRESS',
    'PHONE',
    'EMAIL',
    'SWITCH',
    'NOTE',
    'SIGNATURE'
);


ALTER TYPE public.custom_field_type OWNER TO postgres;

--
-- Name: driver_bank_name; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.driver_bank_name AS ENUM (
    'ABBANK',
    'ACB',
    'AGRIBANK',
    'ANZVL',
    'BAC_A_BANK',
    'BAOVIET_BANK',
    'BIDV',
    'CB',
    'CIMB',
    'CO_OP_BANK',
    'DONG_A_BANK',
    'EXIMBANK',
    'GP_BANK',
    'HD_BANK',
    'HLBVN',
    'HSBC',
    'IVB',
    'KIENLONGBANK',
    'LIEN_VIET_POST_BANK',
    'MBBANK',
    'MSB',
    'NAM_A_BANK',
    'NCB',
    'OCB',
    'OCEAN_BANK',
    'P_VCOM_BANK',
    'PBVN',
    'PG_BANK',
    'SACOMBANK',
    'SAIGONBANK',
    'SCB',
    'SCBVL',
    'SE_A_BANK',
    'SHB',
    'SHBVN',
    'TECHCOMBANK',
    'TP_BANK',
    'UOB',
    'VBSP',
    'VDB',
    'VIB',
    'VIET_A_BANK',
    'VIET_CAPITAL_BANK',
    'VIETBANK',
    'VIETCOMBANK',
    'VIETIN_BANK',
    'VP_BANK',
    'VRB',
    'WOORI'
);


ALTER TYPE public.driver_bank_name OWNER TO postgres;

--
-- Name: driver_license_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.driver_license_type AS ENUM (
    'B1',
    'B2',
    'C',
    'D',
    'E',
    'F',
    'FB2',
    'FC',
    'FE'
);


ALTER TYPE public.driver_license_type OWNER TO postgres;

--
-- Name: driver_status; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.driver_status AS ENUM (
    'ACTIVATED',
    'DEACTIVATE'
);


ALTER TYPE public.driver_status OWNER TO postgres;

--
-- Name: inventory_trans_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.inventory_trans_type AS ENUM (
    'TRANSFER_IN',
    'TRANSFER_OUT',
    'PICK',
    'PUT',
    'INBOUND_IN',
    'INBOUND_OUT',
    'PACKING_IN',
    'PACKING_OUT',
    'OUTBOUND_IN',
    'OUTBOUND_OUT',
    'ADJUST_IN',
    'ADJUST_OUT'
);


ALTER TYPE public.inventory_trans_type OWNER TO postgres;

--
-- Name: metadata_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.metadata_type AS ENUM (
    'ProductUOM',
    'ProductType',
    'WarehouseType',
    'Label',
    'ComboUOM',
    'VehicleType'
);


ALTER TYPE public.metadata_type OWNER TO postgres;

--
-- Name: migration_status; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.migration_status AS ENUM (
    'IN_PROGRESS',
    'COMPLETED'
);


ALTER TYPE public.migration_status OWNER TO postgres;

--
-- Name: order_destination; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.order_destination AS ENUM (
    'WAREHOUSE',
    'CUSTOMER'
);


ALTER TYPE public.order_destination OWNER TO postgres;

--
-- Name: order_priority; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.order_priority AS ENUM (
    'URGENT',
    'HIGH',
    'NORMAL'
);


ALTER TYPE public.order_priority OWNER TO postgres;

--
-- Name: order_source; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.order_source AS ENUM (
    'WMS',
    'OMS'
);


ALTER TYPE public.order_source OWNER TO postgres;

--
-- Name: order_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.order_type AS ENUM (
    'B2B',
    'B2C',
    'B2B_BATCH'
);


ALTER TYPE public.order_type OWNER TO postgres;

--
-- Name: outbound_method; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.outbound_method AS ENUM (
    'FIFO',
    'FEFO',
    'LIFO'
);


ALTER TYPE public.outbound_method OWNER TO postgres;

--
-- Name: partner_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.partner_type AS ENUM (
    'CUSTOMER',
    'SUPPLIER',
    'BOTH'
);


ALTER TYPE public.partner_type OWNER TO postgres;

--
-- Name: product_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.product_type AS ENUM (
    'MATERIAL',
    'PRODUCT',
    'COMBO'
);


ALTER TYPE public.product_type OWNER TO postgres;

--
-- Name: quality_control; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.quality_control AS ENUM (
    'FULL_RECEIVED',
    'FULL_RECEIVED_DAMAGED',
    'INSUFFICIENT',
    'INSUFFICIENT_DAMAGED',
    'RETURN_ALL',
    'RETURN_DAMAGED'
);


ALTER TYPE public.quality_control OWNER TO postgres;

--
-- Name: storage_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.storage_type AS ENUM (
    'NORMAL',
    'COLD',
    'FROZEN'
);


ALTER TYPE public.storage_type OWNER TO postgres;

--
-- Name: system_setting_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.system_setting_type AS ENUM (
    'NINJAVAN_ACCESS_TOKEN',
    'AHAMOVE_ACCESS_TOKEN'
);


ALTER TYPE public.system_setting_type OWNER TO postgres;

--
-- Name: third_party_logistic; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.third_party_logistic AS ENUM (
    'GHN',
    'LALAMOVE',
    'GHTK',
    'NINJA_VAN',
    'AHAMOVE'
);


ALTER TYPE public.third_party_logistic OWNER TO postgres;

--
-- Name: trailer_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.trailer_type AS ENUM (
    'SIDE_KIT_TRAILERS',
    'FLATBED_TRAILERS',
    'LOW_SIDE_KIT_TRAILERS',
    'LOW_BOY_TRAILERS',
    'TANKER_TRAILERS',
    'CONTAINER_20_FT_TRAILERS',
    'CONTAINER_40_FT_TRAILERS',
    'DUMP_TRAILERS',
    'OTHER_TRAILERS'
);


ALTER TYPE public.trailer_type OWNER TO postgres;

--
-- Name: transportation_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.transportation_type AS ENUM (
    'WAREFLEX',
    'THIRD_PARTY_LOGISTIC',
    'SELF_DELIVERY'
);


ALTER TYPE public.transportation_type OWNER TO postgres;

--
-- Name: truck_gps_provider; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.truck_gps_provider AS ENUM (
    'VIETMAP',
    'V_ECOM',
    'VIETTEL',
    'ADSUN',
    'EPOSI',
    'VIETCOM',
    'VIET_TECH',
    'VNET',
    'BINH_AN',
    'BINH_MINH',
    'VIET_GLOBAL',
    'PROTRACK',
    'EUP',
    'VNS',
    'GPS_KHANH_HOI',
    'GPS_ITRACKING',
    'LIKA_GPS',
    'VNETGPS'
);


ALTER TYPE public.truck_gps_provider OWNER TO postgres;

--
-- Name: truck_status; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.truck_status AS ENUM (
    'ACTIVATED',
    'DEACTIVATE'
);


ALTER TYPE public.truck_status OWNER TO postgres;

--
-- Name: truck_type; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.truck_type AS ENUM (
    'REFRIGERATED_TRUCKS',
    'DRY_BOX_TRUCKS',
    'CANVAS_BODY_TRUCKS',
    'MEZZANINE_TRUCKS',
    'LORRY_CRANE_TRUCKS',
    'CYLINDER_LIFT_TRUCKS',
    'DUMP_TRUCKS',
    'TANK_TRUCKS',
    'TRACTOR_TRUCKS',
    'VAN_TRUCKS',
    'OTHER_TRUCKS'
);


ALTER TYPE public.truck_type OWNER TO postgres;

--
-- Name: unit_load_status; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.unit_load_status AS ENUM (
    'DRAFT',
    'ACTIVE',
    'CLOSED'
);


ALTER TYPE public.unit_load_status OWNER TO postgres;

--
-- Name: wms_status_inbound; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.wms_status_inbound AS ENUM (
    'DRAFT',
    'NEW',
    'RECEIVING',
    'RECEIVED',
    'IN_PROGRESS',
    'COMPLETED',
    'CANCELLED',
    'ACCEPTED'
);


ALTER TYPE public.wms_status_inbound OWNER TO postgres;

--
-- Name: wms_status_outbound; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public.wms_status_outbound AS ENUM (
    'DRAFT',
    'NEW',
    'ACCEPTED',
    'PICKING',
    'PICKED',
    'PACKING',
    'PACKED',
    'COMPLETED',
    'CANCELLED',
    'HANDOVER'
);


ALTER TYPE public.wms_status_outbound OWNER TO postgres;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: adjust_request_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.adjust_request_items (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    adjust_request_id text NOT NULL,
    seq integer NOT NULL,
    code text NOT NULL,
    name text,
    sku text,
    package_hu jsonb NOT NULL,
    location jsonb NOT NULL,
    system_quantity numeric,
    cbm numeric,
    adjust_type public.inventory_trans_type NOT NULL,
    adjust_quantity numeric NOT NULL,
    final_quantity numeric,
    reason public.adjust_reason NOT NULL,
    remark text,
    adjust_expiry_date timestamp with time zone,
    inventory_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.adjust_request_items OWNER TO postgres;

--
-- Name: adjust_requests; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.adjust_requests (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.adjust_requests OWNER TO postgres;

--
-- Name: attachments; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.attachments (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    ref_id text NOT NULL,
    ref_type text NOT NULL,
    seq integer DEFAULT 0 NOT NULL,
    url text NOT NULL,
    name text NOT NULL,
    file_type text,
    size bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.attachments OWNER TO postgres;

--
-- Name: checkings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.checkings (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text NOT NULL,
    status public.checking_status DEFAULT 'DRAFT'::public.checking_status NOT NULL,
    vehicle_plate text,
    driver_name text,
    driver_phone text,
    driver_id_no text,
    scheduled_at timestamp with time zone,
    checked_at timestamp with time zone,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.checkings OWNER TO postgres;

--
-- Name: counters; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.counters (
    org_id text NOT NULL,
    name text NOT NULL,
    last_date date DEFAULT CURRENT_DATE NOT NULL,
    current_val integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.counters OWNER TO postgres;

--
-- Name: custom_field_mappings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.custom_field_mappings (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    entity public.custom_field_entity NOT NULL,
    type public.custom_field_mapping_type DEFAULT 'FIELD'::public.custom_field_mapping_type NOT NULL,
    custom_field_id text NOT NULL,
    custom_field_name text NOT NULL,
    custom_field_type public.custom_field_type NOT NULL,
    custom_field_extra_data jsonb,
    display_name text NOT NULL,
    display_on_web boolean DEFAULT false NOT NULL,
    display_on_mobile boolean DEFAULT false NOT NULL,
    is_allow_mobile_modified boolean DEFAULT false NOT NULL,
    is_display_on_document boolean DEFAULT false NOT NULL,
    required boolean DEFAULT false NOT NULL,
    is_head boolean DEFAULT false NOT NULL,
    next text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.custom_field_mappings OWNER TO postgres;

--
-- Name: custom_fields; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.custom_fields (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    type public.custom_field_type NOT NULL,
    extra_data jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.custom_fields OWNER TO postgres;

--
-- Name: districts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.districts (
    id text NOT NULL,
    parent_code text NOT NULL,
    name text NOT NULL,
    name_with_type text,
    type text,
    slug text,
    path text,
    path_with_type text,
    latitude double precision,
    longitude double precision,
    third_party_logistic jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.districts OWNER TO postgres;

--
-- Name: drivers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.drivers (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text NOT NULL,
    user_id text,
    name text NOT NULL,
    phone text NOT NULL,
    email text NOT NULL,
    id_card_no text NOT NULL,
    id_card_issued_date timestamp with time zone NOT NULL,
    id_card_issued_place text NOT NULL,
    address jsonb,
    avatar jsonb,
    license_no text NOT NULL,
    license_expiry_date timestamp with time zone NOT NULL,
    license_type public.driver_license_type,
    emergency_contact_phone text,
    bank_name public.driver_bank_name,
    bank_account_number text,
    bank_account_name text,
    bank_branch_name text,
    status public.driver_status DEFAULT 'ACTIVATED'::public.driver_status NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.drivers OWNER TO postgres;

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
-- Name: inbound_order_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inbound_order_items (
    id text NOT NULL,
    org_id text NOT NULL,
    inbound_order_id text NOT NULL,
    seq integer NOT NULL,
    batch_no text,
    code text,
    name text,
    sku text,
    barcode text,
    uom jsonb,
    package_hu jsonb,
    item_count numeric,
    unit_value numeric,
    total_value numeric,
    gross_weight numeric,
    volume numeric,
    production_date timestamp with time zone,
    shelf_life integer,
    expiry_date timestamp with time zone,
    product_dimension jsonb,
    product_type jsonb,
    measure jsonb
);


ALTER TABLE public.inbound_order_items OWNER TO postgres;

--
-- Name: inbound_orders; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inbound_orders (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    code text NOT NULL,
    warehouse_code text NOT NULL,
    warehouse jsonb NOT NULL,
    transporter jsonb NOT NULL,
    transportation jsonb NOT NULL,
    general jsonb NOT NULL,
    total_count jsonb,
    total_gross_weight numeric,
    total_volume numeric,
    total_value numeric,
    remark text,
    wms_status public.wms_status_inbound DEFAULT 'NEW'::public.wms_status_inbound NOT NULL,
    qc_status public.quality_control,
    source public.order_source DEFAULT 'WMS'::public.order_source NOT NULL,
    ref_oms jsonb,
    allow_create_receipt_note boolean DEFAULT true
);


ALTER TABLE public.inbound_orders OWNER TO postgres;

--
-- Name: inventories; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inventories (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    item_received_date timestamp with time zone,
    batch_no text,
    customer_id text,
    customer_code text,
    item_code text,
    item_package_hu jsonb,
    item_name text,
    item_production_date timestamp with time zone,
    item_expiry_date timestamp with time zone,
    quantity numeric DEFAULT 0 NOT NULL,
    ref_id text,
    ref_code text,
    lot_no text,
    volume numeric,
    weight numeric,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    CONSTRAINT inventories_quantity_check CHECK ((quantity >= (0)::numeric))
);


ALTER TABLE public.inventories OWNER TO postgres;

--
-- Name: inventory_period; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inventory_period (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    start_period timestamp with time zone,
    end_period timestamp with time zone,
    customer_id text,
    customer_code text,
    item_code text,
    item_package_hu jsonb,
    period text,
    import_in_period numeric,
    export_in_period numeric,
    start_stock numeric,
    end_stock numeric,
    locations jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.inventory_period OWNER TO postgres;

--
-- Name: inventory_trans; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.inventory_trans (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    inventory_id text,
    weight numeric,
    volume numeric,
    item_received_date timestamp with time zone,
    batch_no text,
    customer_id text,
    customer_code text,
    item_code text,
    item_package_hu jsonb,
    item_production_date timestamp with time zone,
    item_expiry_date timestamp with time zone,
    location_id text,
    location_code text,
    quantity numeric NOT NULL,
    type public.inventory_trans_type NOT NULL,
    ref_id text,
    ref_code text,
    transaction_id text NOT NULL,
    rfids text[],
    pick_package_hu_id text,
    pick_quantity numeric,
    lot_no text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.inventory_trans OWNER TO postgres;

--
-- Name: labels; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.labels (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    color text,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.labels OWNER TO postgres;

--
-- Name: metadata; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.metadata (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    vi text NOT NULL,
    en text NOT NULL,
    type public.metadata_type NOT NULL,
    system boolean DEFAULT false NOT NULL,
    abr text,
    priority integer,
    "group" text,
    no integer DEFAULT 0 NOT NULL,
    extra jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.metadata OWNER TO postgres;

--
-- Name: migrations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.migrations (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    entity text NOT NULL,
    data jsonb,
    status public.migration_status DEFAULT 'IN_PROGRESS'::public.migration_status NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.migrations OWNER TO postgres;

--
-- Name: outbound_order_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.outbound_order_items (
    id text NOT NULL,
    org_id text NOT NULL,
    outbound_order_id text NOT NULL,
    seq integer NOT NULL,
    outbound_method public.outbound_method,
    code text,
    name text,
    sku text,
    barcode text,
    uom jsonb,
    package_hu jsonb,
    item_count numeric,
    unit_value numeric,
    total_value numeric,
    gross_weight numeric,
    volume numeric,
    production_date timestamp with time zone,
    shelf_life integer,
    expiry_date timestamp with time zone,
    product_dimension jsonb,
    product_type jsonb,
    measure jsonb
);


ALTER TABLE public.outbound_order_items OWNER TO postgres;

--
-- Name: outbound_orders; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.outbound_orders (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    warehouse_code text NOT NULL,
    code text NOT NULL,
    general jsonb NOT NULL,
    total_count jsonb,
    total_gross_weight numeric,
    total_value numeric,
    total_volume numeric,
    remark text,
    wms_status public.wms_status_outbound DEFAULT 'NEW'::public.wms_status_outbound NOT NULL,
    ref_oms jsonb,
    source public.order_source DEFAULT 'WMS'::public.order_source NOT NULL,
    allow_create_picklist boolean DEFAULT false,
    outbound_location jsonb,
    type public.order_type,
    priority public.order_priority,
    priority_number numeric,
    note text,
    transportation jsonb,
    total_cod numeric,
    "from" jsonb,
    "to" jsonb,
    eta timestamp with time zone,
    etd timestamp with time zone,
    customer jsonb,
    picklist_id text,
    picklist_no text,
    batch_order jsonb,
    batch_order_id text
);


ALTER TABLE public.outbound_orders OWNER TO postgres;

--
-- Name: partners; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.partners (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    partner_type public.partner_type DEFAULT 'BOTH'::public.partner_type NOT NULL,
    phone text,
    email text,
    address text,
    tax_code text,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.partners OWNER TO postgres;

--
-- Name: points; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.points (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    latitude double precision,
    longitude double precision,
    address text,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.points OWNER TO postgres;

--
-- Name: product_groups; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.product_groups (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.product_groups OWNER TO postgres;

--
-- Name: products; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.products (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text,
    sku text,
    barcode text,
    product_type public.product_type DEFAULT 'PRODUCT'::public.product_type NOT NULL,
    storage_type public.storage_type DEFAULT 'NORMAL'::public.storage_type NOT NULL,
    uom text,
    weight double precision,
    additional_uoms jsonb,
    combo_items jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.products OWNER TO postgres;

--
-- Name: provinces; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.provinces (
    id text NOT NULL,
    name text NOT NULL,
    name_with_type text,
    type text,
    slug text,
    lat double precision,
    long double precision,
    third_party_logistic jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.provinces OWNER TO postgres;

--
-- Name: system_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.system_settings (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    setting_type public.system_setting_type NOT NULL,
    access_token text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.system_settings OWNER TO postgres;

--
-- Name: transfer_request_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.transfer_request_items (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    transfer_request_id text NOT NULL,
    seq integer NOT NULL,
    item_code text,
    name text,
    sku text,
    uom jsonb,
    package_hu jsonb,
    quantity numeric,
    from_location jsonb,
    to_location jsonb,
    inventory_id text,
    data jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.transfer_request_items OWNER TO postgres;

--
-- Name: transfer_requests; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.transfer_requests (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.transfer_requests OWNER TO postgres;

--
-- Name: trucks; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.trucks (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text NOT NULL,
    truck_plate text NOT NULL,
    truck_type public.truck_type NOT NULL,
    trailer_type public.trailer_type,
    brand text,
    truck_model text,
    manufacture_date timestamp with time zone,
    color text,
    engine_number text,
    chassis_number text,
    gps_provider public.truck_gps_provider,
    registration_capacity double precision,
    registration_number text,
    registration_expiry_date timestamp with time zone,
    subsidized_effective_date timestamp with time zone,
    capacity_by_ton double precision,
    capacity_by_cbm double precision,
    cargo_length double precision,
    support_fuel double precision,
    status public.truck_status DEFAULT 'ACTIVATED'::public.truck_status NOT NULL,
    operation_party text,
    physical_insurance_no text,
    physical_insurance_expiry timestamp with time zone,
    bank_expiry timestamp with time zone,
    driver jsonb,
    vehicle jsonb,
    additional jsonb,
    attachment jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.trucks OWNER TO postgres;

--
-- Name: unit_loads; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.unit_loads (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    code text NOT NULL,
    status public.unit_load_status DEFAULT 'DRAFT'::public.unit_load_status NOT NULL,
    items jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.unit_loads OWNER TO postgres;

--
-- Name: user_settings; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.user_settings (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    user_id text NOT NULL,
    setting jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.user_settings OWNER TO postgres;

--
-- Name: wards; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wards (
    id text NOT NULL,
    parent_code text NOT NULL,
    name text,
    name_with_type text,
    type text,
    slug text,
    path text,
    path_with_type text,
    latitude double precision,
    longitude double precision,
    third_party_logistic jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.wards OWNER TO postgres;

--
-- Name: warehouse_locations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.warehouse_locations (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    warehouse_zone_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    row_no integer DEFAULT 0 NOT NULL,
    column_no integer DEFAULT 0 NOT NULL,
    level_no integer DEFAULT 0 NOT NULL,
    remark text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.warehouse_locations OWNER TO postgres;

--
-- Name: warehouse_zones; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.warehouse_zones (
    id text DEFAULT gen_random_uuid() NOT NULL,
    org_id text NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    remark text,
    total_rows integer DEFAULT 0 NOT NULL,
    total_columns integer DEFAULT 0 NOT NULL,
    total_levels integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_id text,
    updated_by_id text,
    deleted_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL
);


ALTER TABLE public.warehouse_zones OWNER TO postgres;

--
-- Name: adjust_request_items adjust_request_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.adjust_request_items
    ADD CONSTRAINT adjust_request_items_pkey PRIMARY KEY (id);


--
-- Name: adjust_requests adjust_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.adjust_requests
    ADD CONSTRAINT adjust_requests_pkey PRIMARY KEY (id);


--
-- Name: attachments attachments_org_id_ref_id_ref_type_seq_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_org_id_ref_id_ref_type_seq_key UNIQUE (org_id, ref_id, ref_type, seq);


--
-- Name: attachments attachments_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (id);


--
-- Name: checkings checkings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.checkings
    ADD CONSTRAINT checkings_pkey PRIMARY KEY (id);


--
-- Name: counters counters_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.counters
    ADD CONSTRAINT counters_pkey PRIMARY KEY (org_id, name);


--
-- Name: custom_field_mappings custom_field_mappings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.custom_field_mappings
    ADD CONSTRAINT custom_field_mappings_pkey PRIMARY KEY (id);


--
-- Name: custom_fields custom_fields_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.custom_fields
    ADD CONSTRAINT custom_fields_pkey PRIMARY KEY (id);


--
-- Name: districts districts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.districts
    ADD CONSTRAINT districts_pkey PRIMARY KEY (id);


--
-- Name: drivers drivers_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.drivers
    ADD CONSTRAINT drivers_pkey PRIMARY KEY (id);


--
-- Name: goose_db_version goose_db_version_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.goose_db_version
    ADD CONSTRAINT goose_db_version_pkey PRIMARY KEY (id);


--
-- Name: inbound_order_items inbound_order_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbound_order_items
    ADD CONSTRAINT inbound_order_items_pkey PRIMARY KEY (id);


--
-- Name: inbound_orders inbound_orders_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inbound_orders
    ADD CONSTRAINT inbound_orders_pkey PRIMARY KEY (id);


--
-- Name: inventories inventories_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inventories
    ADD CONSTRAINT inventories_pkey PRIMARY KEY (id);


--
-- Name: inventory_period inventory_period_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inventory_period
    ADD CONSTRAINT inventory_period_pkey PRIMARY KEY (id);


--
-- Name: inventory_trans inventory_trans_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.inventory_trans
    ADD CONSTRAINT inventory_trans_pkey PRIMARY KEY (id);


--
-- Name: labels labels_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.labels
    ADD CONSTRAINT labels_pkey PRIMARY KEY (id);


--
-- Name: metadata metadata_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.metadata
    ADD CONSTRAINT metadata_pkey PRIMARY KEY (id);


--
-- Name: migrations migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.migrations
    ADD CONSTRAINT migrations_pkey PRIMARY KEY (id);


--
-- Name: outbound_order_items outbound_order_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.outbound_order_items
    ADD CONSTRAINT outbound_order_items_pkey PRIMARY KEY (id);


--
-- Name: outbound_orders outbound_orders_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.outbound_orders
    ADD CONSTRAINT outbound_orders_pkey PRIMARY KEY (id);


--
-- Name: partners partners_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.partners
    ADD CONSTRAINT partners_pkey PRIMARY KEY (id);


--
-- Name: points points_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.points
    ADD CONSTRAINT points_pkey PRIMARY KEY (id);


--
-- Name: product_groups product_groups_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.product_groups
    ADD CONSTRAINT product_groups_pkey PRIMARY KEY (id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: provinces provinces_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.provinces
    ADD CONSTRAINT provinces_pkey PRIMARY KEY (id);


--
-- Name: system_settings system_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.system_settings
    ADD CONSTRAINT system_settings_pkey PRIMARY KEY (id);


--
-- Name: transfer_request_items transfer_request_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transfer_request_items
    ADD CONSTRAINT transfer_request_items_pkey PRIMARY KEY (id);


--
-- Name: transfer_requests transfer_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transfer_requests
    ADD CONSTRAINT transfer_requests_pkey PRIMARY KEY (id);


--
-- Name: trucks trucks_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.trucks
    ADD CONSTRAINT trucks_pkey PRIMARY KEY (id);


--
-- Name: unit_loads unit_loads_org_id_code_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.unit_loads
    ADD CONSTRAINT unit_loads_org_id_code_key UNIQUE (org_id, code);


--
-- Name: unit_loads unit_loads_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.unit_loads
    ADD CONSTRAINT unit_loads_pkey PRIMARY KEY (id);


--
-- Name: user_settings user_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_settings
    ADD CONSTRAINT user_settings_pkey PRIMARY KEY (id);


--
-- Name: wards wards_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wards
    ADD CONSTRAINT wards_pkey PRIMARY KEY (id);


--
-- Name: warehouse_locations warehouse_locations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.warehouse_locations
    ADD CONSTRAINT warehouse_locations_pkey PRIMARY KEY (id);


--
-- Name: warehouse_zones warehouse_zones_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.warehouse_zones
    ADD CONSTRAINT warehouse_zones_pkey PRIMARY KEY (id);


--
-- Name: ix_adjust_items_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_adjust_items_parent ON public.adjust_request_items USING btree (org_id, adjust_request_id);


--
-- Name: ix_checkings_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_checkings_org ON public.checkings USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_custom_field_mappings_custom_field; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_custom_field_mappings_custom_field ON public.custom_field_mappings USING btree (org_id, custom_field_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_custom_field_mappings_next; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_custom_field_mappings_next ON public.custom_field_mappings USING btree (org_id, entity, type, next) WHERE (deleted_at IS NULL);


--
-- Name: ix_custom_field_mappings_org_entity_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_custom_field_mappings_org_entity_type ON public.custom_field_mappings USING btree (org_id, entity, type) WHERE (deleted_at IS NULL);


--
-- Name: ix_custom_fields_org_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_custom_fields_org_type ON public.custom_fields USING btree (org_id, type) WHERE (deleted_at IS NULL);


--
-- Name: ix_districts_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_districts_parent ON public.districts USING btree (parent_code, name);


--
-- Name: ix_drivers_org_license_expiry; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_drivers_org_license_expiry ON public.drivers USING btree (org_id, license_expiry_date) WHERE (deleted_at IS NULL);


--
-- Name: ix_drivers_org_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_drivers_org_status ON public.drivers USING btree (org_id, status) WHERE (deleted_at IS NULL);


--
-- Name: ix_inbound_items_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_inbound_items_parent ON public.inbound_order_items USING btree (org_id, inbound_order_id);


--
-- Name: ix_inv_trans_inventory; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_inv_trans_inventory ON public.inventory_trans USING btree (org_id, inventory_id);


--
-- Name: ix_inv_trans_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_inv_trans_item ON public.inventory_trans USING btree (org_id, item_code);


--
-- Name: ix_inventories_item; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_inventories_item ON public.inventories USING btree (org_id, item_code, ((item_package_hu ->> 'id'::text)));


--
-- Name: ix_labels_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_labels_org ON public.labels USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_metadata_org_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_metadata_org_type ON public.metadata USING btree (org_id, type) WHERE (deleted_at IS NULL);


--
-- Name: ix_outbound_batch; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_outbound_batch ON public.outbound_orders USING btree (org_id, batch_order_id);


--
-- Name: ix_outbound_items_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_outbound_items_parent ON public.outbound_order_items USING btree (org_id, outbound_order_id);


--
-- Name: ix_partners_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_partners_org ON public.partners USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_points_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_points_org ON public.points USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_product_groups_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_product_groups_org ON public.product_groups USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_products_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_products_org ON public.products USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_provinces_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_provinces_name ON public.provinces USING btree (name);


--
-- Name: ix_transfer_items_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_transfer_items_parent ON public.transfer_request_items USING btree (org_id, transfer_request_id);


--
-- Name: ix_trucks_org_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_trucks_org_status ON public.trucks USING btree (org_id, status) WHERE (deleted_at IS NULL);


--
-- Name: ix_trucks_org_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_trucks_org_type ON public.trucks USING btree (org_id, truck_type) WHERE (deleted_at IS NULL);


--
-- Name: ix_wards_parent; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_wards_parent ON public.wards USING btree (parent_code, name);


--
-- Name: ix_warehouse_locations_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_warehouse_locations_org ON public.warehouse_locations USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_warehouse_locations_zone; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_warehouse_locations_zone ON public.warehouse_locations USING btree (warehouse_zone_id) WHERE (deleted_at IS NULL);


--
-- Name: ix_warehouse_zones_org; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX ix_warehouse_zones_org ON public.warehouse_zones USING btree (org_id) WHERE (deleted_at IS NULL);


--
-- Name: uq_adjust_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_adjust_code ON public.adjust_requests USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_checkings_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_checkings_org_code ON public.checkings USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_custom_field_mappings_org_entity_type_field; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_custom_field_mappings_org_entity_type_field ON public.custom_field_mappings USING btree (org_id, entity, type, custom_field_id) WHERE (deleted_at IS NULL);


--
-- Name: uq_custom_fields_org_type_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_custom_fields_org_type_name ON public.custom_fields USING btree (org_id, type, lower(name)) WHERE (deleted_at IS NULL);


--
-- Name: uq_drivers_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_drivers_org_code ON public.drivers USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_drivers_org_email; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_drivers_org_email ON public.drivers USING btree (org_id, email) WHERE (deleted_at IS NULL);


--
-- Name: uq_drivers_org_id_card_no; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_drivers_org_id_card_no ON public.drivers USING btree (org_id, id_card_no) WHERE (deleted_at IS NULL);


--
-- Name: uq_drivers_org_phone; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_drivers_org_phone ON public.drivers USING btree (org_id, phone) WHERE (deleted_at IS NULL);


--
-- Name: uq_drivers_org_user; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_drivers_org_user ON public.drivers USING btree (org_id, user_id) WHERE ((deleted_at IS NULL) AND (user_id IS NOT NULL));


--
-- Name: uq_inbound_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_inbound_code ON public.inbound_orders USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_inv_period; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_inv_period ON public.inventory_period USING btree (org_id, item_code, ((item_package_hu ->> 'id'::text)), period);


--
-- Name: uq_inv_trans_txid; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_inv_trans_txid ON public.inventory_trans USING btree (org_id, transaction_id);


--
-- Name: uq_labels_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_labels_org_code ON public.labels USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_metadata_org_type_en; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_metadata_org_type_en ON public.metadata USING btree (org_id, type, en) WHERE (deleted_at IS NULL);


--
-- Name: uq_metadata_org_type_vi; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_metadata_org_type_vi ON public.metadata USING btree (org_id, type, vi) WHERE (deleted_at IS NULL);


--
-- Name: uq_migrations_org_name_entity; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_migrations_org_name_entity ON public.migrations USING btree (org_id, name, entity);


--
-- Name: uq_outbound_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_outbound_code ON public.outbound_orders USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_partners_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_partners_org_code ON public.partners USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_points_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_points_org_code ON public.points USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_product_groups_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_product_groups_org_code ON public.product_groups USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_system_settings_org_type; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_system_settings_org_type ON public.system_settings USING btree (org_id, setting_type);


--
-- Name: uq_transfer_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_transfer_code ON public.transfer_requests USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_trucks_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_trucks_org_code ON public.trucks USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_trucks_org_plate; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_trucks_org_plate ON public.trucks USING btree (org_id, truck_plate) WHERE (deleted_at IS NULL);


--
-- Name: uq_user_settings_org_user; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_user_settings_org_user ON public.user_settings USING btree (org_id, user_id);


--
-- Name: uq_warehouse_locations_zone_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_warehouse_locations_zone_code ON public.warehouse_locations USING btree (warehouse_zone_id, code) WHERE (deleted_at IS NULL);


--
-- Name: uq_warehouse_zones_org_code; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_warehouse_zones_org_code ON public.warehouse_zones USING btree (org_id, code) WHERE (deleted_at IS NULL);


--
-- Name: custom_field_mappings custom_field_mappings_custom_field_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.custom_field_mappings
    ADD CONSTRAINT custom_field_mappings_custom_field_id_fkey FOREIGN KEY (custom_field_id) REFERENCES public.custom_fields(id);


--
-- Name: districts districts_parent_code_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.districts
    ADD CONSTRAINT districts_parent_code_fkey FOREIGN KEY (parent_code) REFERENCES public.provinces(id);


--
-- Name: wards wards_parent_code_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wards
    ADD CONSTRAINT wards_parent_code_fkey FOREIGN KEY (parent_code) REFERENCES public.districts(id);


--
-- PostgreSQL database dump complete
--

