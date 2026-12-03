-- Yaklang IR PostgreSQL baseline.
-- Captured from 32727d440009615fd2c24f052c20c1d90063bed4 on PostgreSQL 18.6.

CREATE TABLE audit_edges (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    task_id text,
    result_id integer,
    from_node character(26),
    to_node character(26),
    program_name text,
    risk_feature_hash text,
    edge_type text,
    analysis_step bigint,
    analysis_label text
);

CREATE SEQUENCE audit_edges_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE audit_edges_id_seq OWNED BY audit_edges.id;

CREATE TABLE audit_nodes (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    task_id text,
    result_id integer,
    result_variable text,
    result_index integer,
    risk_hash text,
    risk_feature_hash text,
    rule_name text,
    rule_title text,
    program_name text,
    is_entry_node boolean,
    ir_code_id bigint,
    node_id character(26),
    tmp_value text,
    tmp_value_file_hash text,
    tmp_start_offset integer,
    tmp_end_offset integer,
    verbose_name text
);

CREATE SEQUENCE audit_nodes_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE audit_nodes_id_seq OWNED BY audit_nodes.id;

CREATE TABLE audit_results (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    task_id text,
    result_uuid text,
    rule_name text,
    rule_title text,
    rule_title_zh text,
    rule_purpose text,
    rule_severity text,
    rule_desc text,
    rule_content text,
    alert_desc text,
    program_name text,
    language text,
    kind text,
    risk_count bigint,
    risk_hashs text,
    check_msg text,
    errors text,
    un_value_variable text
);

CREATE SEQUENCE audit_results_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE audit_results_id_seq OWNED BY audit_results.id;

CREATE TABLE ir_codes (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    code_id bigint,
    program_name text,
    version text,
    source_code_start_offset bigint,
    source_code_end_offset bigint,
    source_code_hash text,
    opcode bigint,
    opcode_name text,
    opcode_operator text,
    name text,
    verbose_name text,
    short_verbose_name text,
    string text,
    const_id bigint,
    readable_name text,
    readable_name_short text,
    current_block bigint,
    current_function bigint,
    is_function boolean,
    formal_args text,
    free_values text,
    member_call_args text,
    side_effects text,
    is_variadic boolean,
    return_codes text,
    is_external boolean,
    code_blocks text,
    enter_block bigint,
    exit_block bigint,
    defer_block bigint,
    children_function text,
    parent_function bigint,
    is_block boolean,
    pred_block text,
    succ_block text,
    phis text,
    has_defs boolean,
    users text,
    occulatation text,
    is_object boolean,
    object_members text,
    object_member_pairs text,
    is_object_member boolean,
    object_parent bigint,
    object_key bigint,
    object_owner_pairs text,
    masked_codes text,
    is_masked boolean,
    variable text,
    program_compile_hash text,
    type_id bigint,
    point text,
    pointer text,
    extra_information text,
    const_type text
);

CREATE SEQUENCE ir_codes_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_codes_id_seq OWNED BY ir_codes.id;

CREATE TABLE ir_const_pool_v1 (
    id bigint NOT NULL,
    program_name text NOT NULL,
    const_id bigint NOT NULL,
    kind bigint NOT NULL,
    text_size bigint NOT NULL,
    string text
);

CREATE SEQUENCE ir_const_pool_v1_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_const_pool_v1_id_seq OWNED BY ir_const_pool_v1.id;

CREATE TABLE ir_indices_v1 (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    program_name text NOT NULL,
    value_id bigint NOT NULL,
    variable_id bigint,
    class_id bigint,
    field_id bigint,
    scope_name text,
    owner_value_id bigint,
    version_id bigint
);

CREATE SEQUENCE ir_indices_v1_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_indices_v1_id_seq OWNED BY ir_indices_v1.id;

CREATE TABLE ir_name_pool_v1 (
    program_name text NOT NULL,
    name_id bigint NOT NULL,
    name text NOT NULL
);

CREATE SEQUENCE ir_name_pool_v1_name_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_name_pool_v1_name_id_seq OWNED BY ir_name_pool_v1.name_id;

CREATE TABLE ir_offsets (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    program_name text,
    file_hash text,
    start_offset bigint,
    end_offset bigint,
    variable_name text,
    value_id bigint
);

CREATE SEQUENCE ir_offsets_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_offsets_id_seq OWNED BY ir_offsets.id;

CREATE TABLE ir_programs (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    program_name text,
    project_id bigint,
    description text,
    version text,
    engine_version character varying(255),
    language text,
    program_kind text,
    up_stream text,
    down_stream text,
    file_list text,
    line_count integer DEFAULT 0,
    extra_file text,
    config_input text,
    peephole_size integer,
    base_program_name text,
    file_hash_map text,
    is_overlay boolean,
    overlay_layers text
);

CREATE SEQUENCE ir_programs_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_programs_id_seq OWNED BY ir_programs.id;

CREATE TABLE ir_sources (
    program_name text,
    source_code_hash text,
    folder_path text,
    file_name text,
    quoted_code text,
    is_big_file boolean
);

CREATE TABLE ir_types_v2 (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    type_id bigint NOT NULL,
    kind integer,
    program_name text NOT NULL,
    string text,
    extra_information text
);

CREATE SEQUENCE ir_types_v2_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ir_types_v2_id_seq OWNED BY ir_types_v2.id;

CREATE TABLE project_general_storages (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    key text,
    value text,
    expired_at timestamp with time zone,
    process_env boolean,
    "verbose" text,
    "group" text
);

CREATE SEQUENCE project_general_storages_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE project_general_storages_id_seq OWNED BY project_general_storages.id;

CREATE TABLE report_records (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    title text,
    published_at timestamp with time zone,
    hash text,
    owner text,
    "from" text,
    quoted_json text
);

CREATE SEQUENCE report_records_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE report_records_id_seq OWNED BY report_records.id;

CREATE TABLE ssa_diff_results (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    base_line text,
    compare text,
    rule_name text,
    base_line_risk_hash text,
    compare_risk_hash text,
    status text,
    compare_type text,
    diff_result_kind text,
    hash text
);

CREATE SEQUENCE ssa_diff_results_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ssa_diff_results_id_seq OWNED BY ssa_diff_results.id;

CREATE TABLE ssa_report_record_files (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    report_record_id integer,
    format text,
    file_name text,
    object_key text,
    bucket text,
    content_type text,
    size_bytes bigint,
    sha256 text,
    status text,
    created_by text,
    generation_error text
);

CREATE SEQUENCE ssa_report_record_files_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ssa_report_record_files_id_seq OWNED BY ssa_report_record_files.id;

CREATE TABLE ssa_report_records (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    title text,
    published_at timestamp with time zone,
    hash text,
    owner text,
    "from" text,
    report_type text,
    scope_type text,
    scope_name text,
    project_name text,
    program_name text,
    task_id text,
    task_count bigint,
    scan_batch bigint,
    risk_total bigint,
    risk_critical bigint,
    risk_high bigint,
    risk_medium bigint,
    risk_low bigint,
    source_finished_at timestamp with time zone,
    source_request_json text,
    snapshot_json text,
    preview_json text
);

CREATE SEQUENCE ssa_report_records_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ssa_report_records_id_seq OWNED BY ssa_report_records.id;

CREATE TABLE ssa_risk_disposals (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    task_id text,
    ssa_risk_id bigint,
    risk_feature_hash text NOT NULL,
    status text,
    comment text
);

CREATE SEQUENCE ssa_risk_disposals_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ssa_risk_disposals_id_seq OWNED BY ssa_risk_disposals.id;

CREATE TABLE ssa_risks (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    hash text,
    title text,
    title_verbose text,
    description text,
    solution text,
    risk_type text,
    details text,
    severity text,
    language text,
    is_potential boolean,
    cve text,
    cwe text,
    is_read boolean,
    ignore boolean,
    upload_online boolean,
    cve_access_vector text,
    cve_access_complexity text,
    tags text,
    from_rule text,
    scan_mode text DEFAULT 'ssa'::text,
    program_name text,
    code_source_url text,
    code_range text,
    code_fragment text,
    function_name text,
    line bigint,
    runtime_id text,
    result_id bigint,
    result_uuid text,
    variable text,
    index bigint,
    latest_disposal_status text DEFAULT 'not_set'::text,
    risk_feature_hash text,
    ssa_project_id bigint
);

CREATE SEQUENCE ssa_risks_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE ssa_risks_id_seq OWNED BY ssa_risks.id;

CREATE TABLE syntax_flow_scan_tasks (
    id integer NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    task_id text,
    programs text,
    project_id bigint,
    rules_count bigint,
    status text,
    reason text,
    kind text,
    scan_batch bigint,
    failed_query bigint,
    skip_query bigint,
    success_query bigint,
    risk_count bigint,
    info_count bigint,
    low_count bigint,
    warning_count bigint,
    critical_count bigint,
    high_count bigint,
    total_query bigint,
    config text
);

CREATE SEQUENCE syntax_flow_scan_tasks_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE syntax_flow_scan_tasks_id_seq OWNED BY syntax_flow_scan_tasks.id;

ALTER TABLE ONLY audit_edges ALTER COLUMN id SET DEFAULT nextval('audit_edges_id_seq'::regclass);

ALTER TABLE ONLY audit_nodes ALTER COLUMN id SET DEFAULT nextval('audit_nodes_id_seq'::regclass);

ALTER TABLE ONLY audit_results ALTER COLUMN id SET DEFAULT nextval('audit_results_id_seq'::regclass);

ALTER TABLE ONLY ir_codes ALTER COLUMN id SET DEFAULT nextval('ir_codes_id_seq'::regclass);

ALTER TABLE ONLY ir_const_pool_v1 ALTER COLUMN id SET DEFAULT nextval('ir_const_pool_v1_id_seq'::regclass);

ALTER TABLE ONLY ir_indices_v1 ALTER COLUMN id SET DEFAULT nextval('ir_indices_v1_id_seq'::regclass);

ALTER TABLE ONLY ir_name_pool_v1 ALTER COLUMN name_id SET DEFAULT nextval('ir_name_pool_v1_name_id_seq'::regclass);

ALTER TABLE ONLY ir_offsets ALTER COLUMN id SET DEFAULT nextval('ir_offsets_id_seq'::regclass);

ALTER TABLE ONLY ir_programs ALTER COLUMN id SET DEFAULT nextval('ir_programs_id_seq'::regclass);

ALTER TABLE ONLY ir_types_v2 ALTER COLUMN id SET DEFAULT nextval('ir_types_v2_id_seq'::regclass);

ALTER TABLE ONLY project_general_storages ALTER COLUMN id SET DEFAULT nextval('project_general_storages_id_seq'::regclass);

ALTER TABLE ONLY report_records ALTER COLUMN id SET DEFAULT nextval('report_records_id_seq'::regclass);

ALTER TABLE ONLY ssa_diff_results ALTER COLUMN id SET DEFAULT nextval('ssa_diff_results_id_seq'::regclass);

ALTER TABLE ONLY ssa_report_record_files ALTER COLUMN id SET DEFAULT nextval('ssa_report_record_files_id_seq'::regclass);

ALTER TABLE ONLY ssa_report_records ALTER COLUMN id SET DEFAULT nextval('ssa_report_records_id_seq'::regclass);

ALTER TABLE ONLY ssa_risk_disposals ALTER COLUMN id SET DEFAULT nextval('ssa_risk_disposals_id_seq'::regclass);

ALTER TABLE ONLY ssa_risks ALTER COLUMN id SET DEFAULT nextval('ssa_risks_id_seq'::regclass);

ALTER TABLE ONLY syntax_flow_scan_tasks ALTER COLUMN id SET DEFAULT nextval('syntax_flow_scan_tasks_id_seq'::regclass);

ALTER TABLE ONLY audit_edges
    ADD CONSTRAINT audit_edges_pkey PRIMARY KEY (id);

ALTER TABLE ONLY audit_nodes
    ADD CONSTRAINT audit_nodes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY audit_results
    ADD CONSTRAINT audit_results_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_codes
    ADD CONSTRAINT ir_codes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_const_pool_v1
    ADD CONSTRAINT ir_const_pool_v1_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_indices_v1
    ADD CONSTRAINT ir_indices_v1_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_name_pool_v1
    ADD CONSTRAINT ir_name_pool_v1_pkey PRIMARY KEY (name_id);

ALTER TABLE ONLY ir_offsets
    ADD CONSTRAINT ir_offsets_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_programs
    ADD CONSTRAINT ir_programs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ir_types_v2
    ADD CONSTRAINT ir_types_v2_pkey PRIMARY KEY (id);

ALTER TABLE ONLY project_general_storages
    ADD CONSTRAINT project_general_storages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY report_records
    ADD CONSTRAINT report_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ssa_diff_results
    ADD CONSTRAINT ssa_diff_results_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ssa_report_record_files
    ADD CONSTRAINT ssa_report_record_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ssa_report_records
    ADD CONSTRAINT ssa_report_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ssa_risk_disposals
    ADD CONSTRAINT ssa_risk_disposals_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ssa_risks
    ADD CONSTRAINT ssa_risks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY syntax_flow_scan_tasks
    ADD CONSTRAINT syntax_flow_scan_tasks_pkey PRIMARY KEY (id);

CREATE INDEX idx_audit_edges_deleted_at ON audit_edges USING btree (deleted_at);

CREATE INDEX idx_audit_edges_edge_type ON audit_edges USING btree (edge_type);

CREATE INDEX idx_audit_edges_from_node ON audit_edges USING btree (from_node);

CREATE INDEX idx_audit_edges_program_name ON audit_edges USING btree (program_name);

CREATE INDEX idx_audit_edges_result_id ON audit_edges USING btree (result_id);

CREATE INDEX idx_audit_edges_risk_feature_hash ON audit_edges USING btree (risk_feature_hash);

CREATE INDEX idx_audit_edges_task_id ON audit_edges USING btree (task_id);

CREATE INDEX idx_audit_edges_to_node ON audit_edges USING btree (to_node);

CREATE INDEX idx_audit_nodes_deleted_at ON audit_nodes USING btree (deleted_at);

CREATE INDEX idx_audit_nodes_is_entry_node ON audit_nodes USING btree (is_entry_node);

CREATE INDEX idx_audit_nodes_node_id ON audit_nodes USING btree (node_id);

CREATE INDEX idx_audit_nodes_program_name ON audit_nodes USING btree (program_name);

CREATE INDEX idx_audit_nodes_result_id ON audit_nodes USING btree (result_id);

CREATE INDEX idx_audit_nodes_result_index ON audit_nodes USING btree (result_index);

CREATE INDEX idx_audit_nodes_result_variable ON audit_nodes USING btree (result_variable);

CREATE INDEX idx_audit_nodes_risk_feature_hash ON audit_nodes USING btree (risk_feature_hash);

CREATE INDEX idx_audit_nodes_rule_name ON audit_nodes USING btree (rule_name);

CREATE INDEX idx_audit_nodes_task_id ON audit_nodes USING btree (task_id);

CREATE INDEX idx_audit_results_deleted_at ON audit_results USING btree (deleted_at);

CREATE INDEX idx_audit_results_kind ON audit_results USING btree (kind);

CREATE INDEX idx_audit_results_program_name ON audit_results USING btree (program_name);

CREATE INDEX idx_audit_results_result_uuid ON audit_results USING btree (result_uuid);

CREATE INDEX idx_audit_results_task_id ON audit_results USING btree (task_id);

CREATE INDEX idx_ir_codes_program_const ON ir_codes USING btree (program_name, const_id) WHERE (const_id <> 0);

CREATE INDEX idx_ir_codes_program_opcode ON ir_codes USING btree (program_name, opcode);

CREATE INDEX idx_ir_const_pool_program_size ON ir_const_pool_v1 USING btree (program_name, text_size);

CREATE INDEX idx_ir_indices_program_value ON ir_indices_v1 USING btree (program_name, value_id);

CREATE INDEX idx_ir_name_pool_program_name_name ON ir_name_pool_v1 USING btree (program_name, name);

CREATE INDEX idx_ir_offsets_file_hash ON ir_offsets USING btree (file_hash);

CREATE INDEX idx_ir_programs_base_program_name ON ir_programs USING btree (base_program_name);

CREATE INDEX idx_ir_programs_deleted_at ON ir_programs USING btree (deleted_at);

CREATE INDEX idx_ir_programs_is_overlay ON ir_programs USING btree (is_overlay);

CREATE INDEX idx_ir_programs_language ON ir_programs USING btree (language);

CREATE INDEX idx_ir_programs_program_kind ON ir_programs USING btree (program_kind);

CREATE INDEX idx_ir_programs_version ON ir_programs USING btree (version);

CREATE INDEX idx_ir_sources_program_name ON ir_sources USING btree (program_name);

CREATE INDEX idx_ir_sources_source_code_hash ON ir_sources USING btree (source_code_hash);

CREATE INDEX idx_project_general_storages_deleted_at ON project_general_storages USING btree (deleted_at);

CREATE INDEX idx_report_records_deleted_at ON report_records USING btree (deleted_at);

CREATE INDEX idx_ssa_diff_results_deleted_at ON ssa_diff_results USING btree (deleted_at);

CREATE INDEX idx_ssa_report_record_files_created_by ON ssa_report_record_files USING btree (created_by);

CREATE INDEX idx_ssa_report_record_files_deleted_at ON ssa_report_record_files USING btree (deleted_at);

CREATE INDEX idx_ssa_report_record_files_format ON ssa_report_record_files USING btree (format);

CREATE INDEX idx_ssa_report_record_files_report_record_id ON ssa_report_record_files USING btree (report_record_id);

CREATE INDEX idx_ssa_report_record_files_sha256 ON ssa_report_record_files USING btree (sha256);

CREATE INDEX idx_ssa_report_record_files_status ON ssa_report_record_files USING btree (status);

CREATE INDEX idx_ssa_report_records_deleted_at ON ssa_report_records USING btree (deleted_at);

CREATE INDEX idx_ssa_report_records_from ON ssa_report_records USING btree ("from");

CREATE INDEX idx_ssa_report_records_owner ON ssa_report_records USING btree (owner);

CREATE INDEX idx_ssa_report_records_program_name ON ssa_report_records USING btree (program_name);

CREATE INDEX idx_ssa_report_records_project_name ON ssa_report_records USING btree (project_name);

CREATE INDEX idx_ssa_report_records_published_at ON ssa_report_records USING btree (published_at);

CREATE INDEX idx_ssa_report_records_report_type ON ssa_report_records USING btree (report_type);

CREATE INDEX idx_ssa_report_records_scan_batch ON ssa_report_records USING btree (scan_batch);

CREATE INDEX idx_ssa_report_records_scope_type ON ssa_report_records USING btree (scope_type);

CREATE INDEX idx_ssa_report_records_source_finished_at ON ssa_report_records USING btree (source_finished_at);

CREATE INDEX idx_ssa_report_records_task_id ON ssa_report_records USING btree (task_id);

CREATE INDEX idx_ssa_risk_disposals_deleted_at ON ssa_risk_disposals USING btree (deleted_at);

CREATE INDEX idx_ssa_risk_disposals_risk_feature_hash ON ssa_risk_disposals USING btree (risk_feature_hash);

CREATE INDEX idx_ssa_risk_disposals_ssa_risk_id ON ssa_risk_disposals USING btree (ssa_risk_id);

CREATE INDEX idx_ssa_risk_disposals_status ON ssa_risk_disposals USING btree (status);

CREATE INDEX idx_ssa_risk_disposals_task_id ON ssa_risk_disposals USING btree (task_id);

CREATE INDEX idx_ssa_risks_code_source_url ON ssa_risks USING btree (code_source_url);

CREATE INDEX idx_ssa_risks_deleted_at ON ssa_risks USING btree (deleted_at);

CREATE INDEX idx_ssa_risks_function_name ON ssa_risks USING btree (function_name);

CREATE INDEX idx_ssa_risks_latest_disposal_status ON ssa_risks USING btree (latest_disposal_status);

CREATE INDEX idx_ssa_risks_line ON ssa_risks USING btree (line);

CREATE INDEX idx_ssa_risks_program_name ON ssa_risks USING btree (program_name);

CREATE INDEX idx_ssa_risks_result_uuid ON ssa_risks USING btree (result_uuid);

CREATE INDEX idx_ssa_risks_risk_feature_hash ON ssa_risks USING btree (risk_feature_hash);

CREATE INDEX idx_ssa_risks_runtime_id ON ssa_risks USING btree (runtime_id);

CREATE INDEX idx_ssa_risks_scan_mode ON ssa_risks USING btree (scan_mode);

CREATE INDEX idx_ssa_risks_severity ON ssa_risks USING btree (severity);

CREATE INDEX idx_ssa_risks_ssa_project_id ON ssa_risks USING btree (ssa_project_id);

CREATE INDEX idx_syntax_flow_scan_tasks_deleted_at ON syntax_flow_scan_tasks USING btree (deleted_at);

CREATE INDEX idx_syntax_flow_scan_tasks_programs ON syntax_flow_scan_tasks USING btree (programs);

CREATE INDEX idx_syntax_flow_scan_tasks_project_id ON syntax_flow_scan_tasks USING btree (project_id);

CREATE INDEX idx_syntax_flow_scan_tasks_scan_batch ON syntax_flow_scan_tasks USING btree (scan_batch);

CREATE UNIQUE INDEX uix_ir_programs_program_name ON ir_programs USING btree (program_name);

CREATE UNIQUE INDEX uix_project_general_storages_key ON project_general_storages USING btree (key);

CREATE UNIQUE INDEX uix_report_records_hash ON report_records USING btree (hash);

CREATE UNIQUE INDEX uix_ssa_report_record_files_object_key ON ssa_report_record_files USING btree (object_key);

CREATE UNIQUE INDEX uix_ssa_report_records_hash ON ssa_report_records USING btree (hash);

CREATE UNIQUE INDEX uix_ssa_risks_hash ON ssa_risks USING btree (hash);

CREATE UNIQUE INDEX uix_syntax_flow_scan_tasks_task_id ON syntax_flow_scan_tasks USING btree (task_id);

CREATE UNIQUE INDEX ux_ir_codes_program_code ON ir_codes USING btree (program_name, code_id);

CREATE UNIQUE INDEX ux_ir_const_pool_program_const ON ir_const_pool_v1 USING btree (program_name, const_id);

CREATE UNIQUE INDEX ux_ir_offsets_program_value_file_range ON ir_offsets USING btree (program_name, value_id, file_hash, start_offset, end_offset, COALESCE(variable_name, ''::text));

CREATE UNIQUE INDEX ux_ir_types_program_type ON ir_types_v2 USING btree (program_name, type_id);
