# Falcon Fencing PoC - Requirements Document

## Problem Statement

Creating accurate estimates is a **critical challenge** for Falcon Fencing, with pricing accuracy directly impacting business success.

### Current Pain Points

| Issue | Impact | Risk Level |
|-------|--------|------------|
| **Manual Pricing** | Time-consuming estimate creation | ⚠️ Medium |
| **Price Fluctuations** | Inaccurate material costs | 🔴 High |
| **Competition Risk** | Overbidding loses customers | 🔴 High |
| **Profit Loss** | Underbidding causes losses | 🔴 High |

> **The Challenge**: Balancing competitive pricing with profitability while maintaining estimate accuracy.

---

## 💡 Solution Overview

**Falcon Fencing MVP** will provide:

- **Real-time pricing** from multiple retailers
- **Automated estimate calculations** 
- **Multi-retailer comparison** (Home Depot vs Lowes)

**POST MVP** will provide:
- **Easy-to-use interface** for rapid quote generation
- **Materials Metrics Overtime** for visibility into materials from a given period
- **Project Bid History** -> visibility on various bids with advanced queries to improve future bids
- **Bid Enhancements** 
  -  include distance to customer (from Falcon Fencing) -> EX: If 30mins awa
  -  

---

## 📊 Business Impact

### ✅ Benefits

| Benefit | Description | Expected Improvement |
|---------|-------------|---------------------|
| **Faster Estimates** | Automated pricing reduces manual work | 🚀 70% time reduction |
| **Price Accuracy** | Real-time data ensures current pricing | 📈 95% accuracy target |
| **Competitive Edge** | Quick, accurate quotes win more bids | 💼 25% more conversions |
| **Profit Protection** | Accurate costing prevents losses | 💰 15% margin improvement |

### 🔴 Risks Mitigated

- **Overbidding** → Customers choose competitors
- **Underbidding** → Falcon Fencing takes financial losses
- **Slow Response** → Lost opportunities to faster competitors

---

## 🎫 User Story

### Primary User: **Fence Bidder** 👷‍♂️

```gherkin
As a fence bidder at Falcon Fencing
I want to input project specifications and get real-time material pricing
So that I can create accurate, competitive estimates quickly
```

### Input Parameters

| Parameter | Type | Options | Default | Required |
|-----------|------|---------|---------|----------|
| `fence_type` | String | `privacy`, `shadowbox` | `privacy` | ✅ |
| `fence_distance` | Number | Square feet | - | ✅ |
| `num_gates` | Integer | Count of gates | `0` | ❌ |
| `address` | string | Project Address | `TBD` | ❌ |
| `customer_name` | string | Name of Customer | `TBD` | ❌ |

### Expected Output

```json
{
  "estimate_id": "EST-2025-001",
  "project_summary": {
    "fence_type": "privacy",
    "total_area": 200,
    "gates": 1
  },
  "material_costs": {
    "lowes_total": 1250.00,
    "homedepot_total": 1189.50,
    "recommended_retailer": "Home Depot"
  },
  "labor_estimate": 800.00,
  "total_estimate": 1989.50,
  "profit_margin": "15%"
}
```

---

## 🔧 Technical Requirements

### Functional Requirements

#### Core Features
- [ ] **Price Scraping Engine**
  - Real-time data from Lowes & Home Depot
  - Material price tracking and history
  - Inventory availability checking

- [ ] **Estimate Calculator**
  - Material quantity calculations
  - Labor cost integration
  - Profit margin application

- [ ] **Comparison Engine**
  - Multi-retailer price comparison
  - Best value recommendations
  - Cost optimization suggestions

#### API Endpoints [ WIP ]

```
POST  /api/v1/projects         # Create new project estimate
GET   /api/v1/projects         # Retrieve project estimate. Many optional params: id, address, customer_name
GET   /api/v1/materials        # Get current material prices
```

---

## Success Metrics

### Key Performance Indicators (KPIs)

| Metric | Current State | Target | Timeline |
|--------|---------------|--------|----------|
| **Estimate Creation Time** | 45 minutes | 15 minutes | Q1 2025 |
| **Price Accuracy** | 75% | 95% | Q1 2025 |
| **Bid Win Rate** | 60% | 75% | Q2 2025 |
| **Profit Margin** | 12% | 15% | Q2 2025 |
