-- --------------------------------------------------------------------------------------
-- Falcon Fencing Database
-- --------------------------------------------------------------------------------------
--
-- Version 1.0
-- Author  Kai Esping
-- 
-- ---------------------------------------------------------------------------------------

-- Create extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create materials master table
CREATE TABLE materials (
    id                     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    retailer               VARCHAR (50), 
    fence_picket_price     DOUBLE PRECISION,
    fence_picket_inventory INTEGER         ,
    cement_price           DOUBLE PRECISION,
    cement_price_inventory INTEGER         ,
    fence_post_price       DOUBLE PRECISION,
    fence_post_inventory   INTEGER         ,
    nails_price            DOUBLE PRECISION,
    nails_inventory        INTEGER         ,
    gate_price             DOUBLE PRECISION,
    gate_inventory         INTEGER         ,
    hinges_price           DOUBLE PRECISION,
    hinges_inventory       INTEGER         ,
    latch_price            DOUBLE PRECISION,
    latch_inventory        INTEGER         ,
    total_price            DOUBLE PRECISION,
    created_at             TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create materials master table
CREATE TABLE project (
    id                     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_name          TEXT,
    customer_address       TEXT,
    customer_phone         TEXT,
    customer_email         TEXT,
    project_name           TEXT,
    project_description    TEXT,
    fence_type             VARCHAR (50), -- 'privacy', 'shadowbox'
    picket_type             VARCHAR (50), -- 'cedar', 'pine'
    fence_distance         INTEGER,
    is_accepted            BOOLEAN DEFAULT TRUE,
    is_completed           BOOLEAN DEFAULT FALSE,
    -- lowes_estimate_id      UUID REFERENCES materials(id),
    home_depot_estimate_id UUID REFERENCES materials(id),
    -- actual_materials_id    UUID REFERENCES materials(id),
    created_at             TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
