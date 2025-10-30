-- --------------------------------------------------------------------------------------
-- Sample Data - Home Depot Materials for Different Store Locations
-- --------------------------------------------------------------------------------------

-- Fayetteville Home Depot Store #1 - Standard Pricing
INSERT INTO materials (
    retailer, 
    fence_picket_price, fence_picket_inventory,
    cement_price, cement_price_inventory,
    fence_post_price, fence_post_inventory,
    nails_price, nails_inventory,
    gate_price, gate_inventory,
    hinges_price, hinges_inventory,
    latch_price, latch_inventory,
    total_price
) VALUES (
    'Fayetteville Home Depot',
    2.50, 2333,  -- Cedar Fence Pickets
    6.50, 200,   -- 80 lb. Concrete Mix
    10.25, 567,  -- 4x4x8 Pressure-Treated Posts
    84.00, 4,    -- 2x4x8 Lumber (for bracing/nails estimate)
    45.99, 0,    -- Gate Sets (out of stock but priced)
    12.50, 0,    -- Hinges (out of stock but priced)
    8.99, 0,     -- Latch (out of stock but priced)
    170.73       -- Total estimate
);

-- Fayetteville Home Depot Store #2 - Weekend Promotion
INSERT INTO materials (
    retailer, 
    fence_picket_price, fence_picket_inventory,
    cement_price, cement_price_inventory,
    fence_post_price, fence_post_inventory,
    nails_price, nails_inventory,
    gate_price, gate_inventory,
    hinges_price, hinges_inventory,
    latch_price, latch_inventory,
    total_price
) VALUES (
    'Rogers Home Depot',
    2.50, 2333,  -- Cedar Fence Pickets
    6.50, 200,   -- Fast-Setting Concrete Mix
    10.25, 567,  -- 4x4x8 Pressure-Treated Posts
    84.00, 4,    -- 2x4x8 Lumber
    42.99, 55,   -- Gate Sets (promotional price)
    11.75, 333,  -- Hinges available
    7.99, 333,   -- Latch available (promotional)
    165.98       -- Total with promotions
);
