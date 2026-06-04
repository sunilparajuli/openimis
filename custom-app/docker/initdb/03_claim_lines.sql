-- Claim items + services so the claim detail page has something to show.
-- Two flat tables on purpose (openIMIS keeps them separate).

DROP TABLE IF EXISTS "tblClaimItems"    CASCADE;
DROP TABLE IF EXISTS "tblClaimServices" CASCADE;

CREATE TABLE "tblClaimItems" (
    "ClaimItemID"  BIGSERIAL PRIMARY KEY,
    "ClaimID"      BIGINT NOT NULL REFERENCES "tblClaim"("ClaimID") ON DELETE CASCADE,
    "ItemCode"     VARCHAR(50)  NOT NULL,
    "ItemName"     VARCHAR(200) NOT NULL,
    "QtyProvided"  NUMERIC(18,2) NOT NULL DEFAULT 1,
    "PriceAsked"   NUMERIC(18,2) NOT NULL DEFAULT 0,
    "PriceApproved" NUMERIC(18,2),
    "Status"       INT NOT NULL DEFAULT 1,
    "ValidityFrom" TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);
CREATE INDEX ix_claim_items_claim ON "tblClaimItems" ("ClaimID");

CREATE TABLE "tblClaimServices" (
    "ClaimServiceID" BIGSERIAL PRIMARY KEY,
    "ClaimID"        BIGINT NOT NULL REFERENCES "tblClaim"("ClaimID") ON DELETE CASCADE,
    "ServiceCode"    VARCHAR(50)  NOT NULL,
    "ServiceName"    VARCHAR(200) NOT NULL,
    "QtyProvided"    NUMERIC(18,2) NOT NULL DEFAULT 1,
    "PriceAsked"     NUMERIC(18,2) NOT NULL DEFAULT 0,
    "PriceApproved"  NUMERIC(18,2),
    "Status"         INT NOT NULL DEFAULT 1,
    "ValidityFrom"   TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);
CREATE INDEX ix_claim_services_claim ON "tblClaimServices" ("ClaimID");

-- Seed: a couple of lines per claim
INSERT INTO "tblClaimItems"
    ("ClaimID","ItemCode","ItemName","QtyProvided","PriceAsked","PriceApproved","Status") VALUES
    (1, 'I001', 'Paracetamol 500mg (tab)',     20, 300.00,  300.00, 1),
    (1, 'I002', 'Amoxicillin 500mg (cap)',     14, 700.00,  700.00, 1),
    (2, 'I001', 'Paracetamol 500mg (tab)',     10, 150.00,  150.00, 1),
    (3, 'I003', 'IV Saline 500ml',              4, 800.00,    NULL, 1),
    (4, 'I004', 'Surgical gloves (pair)',       8, 240.00,    NULL, 1),
    (5, 'I005', 'Antiseptic 100ml',             2, 200.00,    0.00, 16),
    (6, 'I001', 'Paracetamol 500mg (tab)',     30, 450.00,    NULL, 1),
    (7, 'I006', 'Bandage roll',                10, 500.00,  500.00, 1),
    (8, 'I001', 'Paracetamol 500mg (tab)',     15, 225.00,    NULL, 1);

INSERT INTO "tblClaimServices"
    ("ClaimID","ServiceCode","ServiceName","QtyProvided","PriceAsked","PriceApproved","Status") VALUES
    (1, 'S001', 'Outpatient consultation',   1, 500.00,  450.00, 1),
    (2, 'S001', 'Outpatient consultation',   1, 630.00,  630.00, 1),
    (3, 'S002', 'Inpatient bed/day',         3, 2400.00,   NULL, 1),
    (4, 'S003', 'Minor procedure',           1, 300.00,   NULL, 1),
    (5, 'S001', 'Outpatient consultation',   1, 700.00,    0.00, 16),
    (6, 'S002', 'Inpatient bed/day',         5, 4050.00,   NULL, 1),
    (7, 'S004', 'Lab tests bundle',          1, 1700.00, 1600.00, 1),
    (8, 'S001', 'Outpatient consultation',   1, 875.00,    NULL, 1);
