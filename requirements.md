# Falcon Fencing PoC - Requirements Document

## Problem Statement

Creating accurate estimates is a **critical challenge** for Falcon Fencing, with pricing accuracy directly impacting business success.

### Current Pain Points

| Issue | Impact | Risk Level |
|-------|--------|------------|
| **Manual Pricing** | Time-consuming estimate creation | ⚠️ Medium |
| **Inventory Fluctuations** | Time-consuming trips  | ⚠️ Medium |
| **Price Fluctuations** | Inaccurate material costs | 🔴 High |
| **Competition Risk** | Overbidding loses customers | 🔴 High |
| **Profit Loss** | Underbidding causes losses | 🔴 High |

> **The Challenge**: Balancing competitive pricing with profitability while maintaining estimate accuracy.

---

## 💡 Solution Overview

**Falcon Fencing MVP** will provide:

- **Real-time pricing/inventory** from home depot
- **Historical records of pricing/inventory** from home depot
- **Automated estimate calculations** (CRUD Operations for Projects)

**POST MVP** will provide:
- **User Interface** for rapid quote generation
- **Advanced Metrics on pricing/inventory** for visibility into materials from a given period
- **Lowes Scrapper** pull data from Lowes to compare prices/inventory
- **Send Email Alerts** Low Inventory/spike in prices
- **Project Bid History** -> visibility on various bids with advanced queries to improve future bids
- **Email Notifications Few New Projects** Send project bid to customer / Faclon Fencing. Enable Customers to Accept a Bid
- **Email Notifications Collecting Payments** Ping Customers with Completed Projects who haven't paid
- **Queued Accepted Projects** Reduce Need to Manually Keep Track of Project Order
- **Bid Enhancements** 
  -  include distance to customer (from Falcon Fencing) -> EX: If 2hr away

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
| `picket_type` | String | `cedar`, `pine` | `cedar` | ✅ |
| `fence_distance` | Number | Square feet | - | ✅ |
| `num_gates` | Integer | Count of gates | `0` | ❌ |
| `address` | string | Project Address | `TBD` | ❌ |
| `customer_name` | string | Name of Customer | `TBD` | ❌ |

---


#### API Endpoints [ WIP ]

```
POST  /api/v1/projects           # Create new project estimate
PUT  /api/v1/projects/{id}        # Update a project estimate
DEL  /api/v1/projects/{id}        # Delete a project estimate
GET  /api/v1/projects            # Retrieve project estimate. Many optional params: id, address, customer_name
GET   /api/v1/materials          # Get current material prices
GET   /api/v1/materials/metrics  # Get material metrics over a time period
```

---

## Success Metrics

### Key Performance Indicators (KPIs)

| Metric | Current State | Target | Timeline |
|--------|---------------|--------|----------|
| **Estimate Creation Time** | 20 minutes | 10 minutes | Q1 2025 |
| **Price Accuracy** | 75% | 95% | Q1 2025 |
| **Bid Win Rate** | 60% | 75% | Q2 2025 |
| **Profit Margin** | 12% | 15% | Q2 2025 |
