-- Roles & rights (openIMIS numeric right convention 111xxx for claims)
DROP TABLE IF EXISTS "tblUserRole"  CASCADE;
DROP TABLE IF EXISTS "tblRoleRight" CASCADE;
DROP TABLE IF EXISTS "tblRoles"     CASCADE;

CREATE TABLE "tblRoles" (
    "RoleID"       BIGSERIAL PRIMARY KEY,
    "RoleName"     VARCHAR(100) NOT NULL,
    "IsSystem"     BOOLEAN NOT NULL DEFAULT FALSE,
    "ValidityFrom" TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);

CREATE TABLE "tblRoleRight" (
    "RoleRightID"  BIGSERIAL PRIMARY KEY,
    "RoleID"       BIGINT NOT NULL REFERENCES "tblRoles"("RoleID") ON DELETE CASCADE,
    "RightID"      INT    NOT NULL,
    "ValidityFrom" TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);
CREATE INDEX ix_roleright_role ON "tblRoleRight" ("RoleID");

CREATE TABLE "tblUserRole" (
    "UserRoleID"   BIGSERIAL PRIMARY KEY,
    "UserID"       BIGINT NOT NULL REFERENCES "tblUsers"("UserID") ON DELETE CASCADE,
    "RoleID"       BIGINT NOT NULL REFERENCES "tblRoles"("RoleID") ON DELETE CASCADE,
    "ValidityFrom" TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);
CREATE INDEX ix_userrole_user ON "tblUserRole" ("UserID");

INSERT INTO "tblRoles" ("RoleName", "IsSystem") VALUES
    ('Admin',          TRUE),
    ('Claim Officer',  TRUE),
    ('Claim Reviewer', TRUE);

-- Standard openIMIS claim rights (111xxx)
--   111001 search   111002 add    111004 delete  111005 load
--   111007 submit   111008 review 111010 update  111011 process
INSERT INTO "tblRoleRight" ("RoleID","RightID") VALUES
    -- Admin: everything
    (1, 111001),(1, 111002),(1, 111004),(1, 111005),(1, 111007),
    (1, 111008),(1, 111010),(1, 111011),
    -- Claim Officer: search/add/load/update/submit
    (2, 111001),(2, 111002),(2, 111005),(2, 111010),(2, 111007),
    -- Claim Reviewer: search/load/review/process
    (3, 111001),(3, 111005),(3, 111008),(3, 111011);

-- Assign admin user -> Admin role; demo user -> Claim Officer
INSERT INTO "tblUserRole" ("UserID","RoleID")
SELECT u."UserID", r."RoleID"
FROM "tblUsers" u, "tblRoles" r
WHERE (u."LoginName"='admin' AND r."RoleName"='Admin')
   OR (u."LoginName"='demo'  AND r."RoleName"='Claim Officer');

-- ---- Lookups: items, services, claim admins, ICD ----

DROP TABLE IF EXISTS "tblItems"      CASCADE;
DROP TABLE IF EXISTS "tblServices"   CASCADE;
DROP TABLE IF EXISTS "tblClaimAdmin" CASCADE;
DROP TABLE IF EXISTS "tblICDCodes"   CASCADE;

CREATE TABLE "tblItems" (
    "ItemID"         BIGSERIAL PRIMARY KEY,
    "ItemCode"       VARCHAR(20)  NOT NULL,
    "ItemName"       VARCHAR(200) NOT NULL,
    "ItemPrice"      NUMERIC(18,2) NOT NULL DEFAULT 0,
    "MaximumAmount"  NUMERIC(18,2),
    "ValidityFrom"   TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);

CREATE TABLE "tblServices" (
    "ServiceID"      BIGSERIAL PRIMARY KEY,
    "ServiceCode"    VARCHAR(20)  NOT NULL,
    "ServiceName"    VARCHAR(200) NOT NULL,
    "ServicePrice"   NUMERIC(18,2) NOT NULL DEFAULT 0,
    "PackageType"    VARCHAR(1)   NOT NULL DEFAULT 'S',   -- S/P/F
    "MaximumAmount"  NUMERIC(18,2),
    "ValidityFrom"   TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);

CREATE TABLE "tblClaimAdmin" (
    "ClaimAdminID"   BIGSERIAL PRIMARY KEY,
    "Code"           VARCHAR(20)  NOT NULL,
    "LastName"       VARCHAR(100),
    "OtherNames"     VARCHAR(100),
    "HFID"           BIGINT REFERENCES "tblHF"("HfID"),
    "ValidityFrom"   TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);

CREATE TABLE "tblICDCodes" (
    "ICDID"          BIGSERIAL PRIMARY KEY,
    "ICDCode"        VARCHAR(10)  NOT NULL,
    "ICDName"        VARCHAR(255) NOT NULL,
    "ValidityFrom"   TIMESTAMP NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);

INSERT INTO "tblItems" ("ItemCode","ItemName","ItemPrice","MaximumAmount") VALUES
    ('I001','Paracetamol 500mg (tab)',    15.00, 50),
    ('I002','Amoxicillin 500mg (cap)',    50.00, 30),
    ('I003','IV Saline 500ml',           200.00, 10),
    ('I004','Surgical gloves (pair)',     30.00, 20),
    ('I005','Antiseptic 100ml',          100.00,  5),
    ('I006','Bandage roll',               50.00, 10),
    ('I007','Cotton wool 100g',           40.00,  5),
    ('I008','Syringe 5ml',                12.00, 20);

INSERT INTO "tblServices" ("ServiceCode","ServiceName","ServicePrice","PackageType") VALUES
    ('S001','Outpatient consultation',   500.00, 'S'),
    ('S002','Inpatient bed / day',       800.00, 'S'),
    ('S003','Minor procedure',           300.00, 'S'),
    ('S004','Lab tests bundle',         1700.00, 'P'),
    ('S005','X-ray chest',               600.00, 'S'),
    ('S006','Antenatal visit',           450.00, 'S');

INSERT INTO "tblClaimAdmin" ("Code","LastName","OtherNames","HFID") VALUES
    ('CA001','Administrator','System', 1),
    ('CA002','Demo',         'User',   2),
    ('CA003','Sharma',       'Hari',   3);

INSERT INTO "tblICDCodes" ("ICDCode","ICDName") VALUES
    ('A00','Cholera'),
    ('A01','Typhoid fever'),
    ('B50','Plasmodium falciparum malaria'),
    ('J18','Pneumonia, unspecified'),
    ('K35','Acute appendicitis'),
    ('O80','Single spontaneous delivery'),
    ('R10','Abdominal and pelvic pain'),
    ('R50','Fever of other and unknown origin');

-- ---- Extend tblClaim with the header fields openIMIS uses ----
ALTER TABLE "tblClaim"
    ADD COLUMN IF NOT EXISTS "DateFrom"     DATE,
    ADD COLUMN IF NOT EXISTS "DateTo"       DATE,
    ADD COLUMN IF NOT EXISTS "VisitType"    VARCHAR(1) DEFAULT 'O',
    ADD COLUMN IF NOT EXISTS "ICDID"        BIGINT REFERENCES "tblICDCodes"("ICDID"),
    ADD COLUMN IF NOT EXISTS "ICD1ID"       BIGINT REFERENCES "tblICDCodes"("ICDID"),
    ADD COLUMN IF NOT EXISTS "ICD2ID"       BIGINT REFERENCES "tblICDCodes"("ICDID"),
    ADD COLUMN IF NOT EXISTS "ICD3ID"       BIGINT REFERENCES "tblICDCodes"("ICDID"),
    ADD COLUMN IF NOT EXISTS "ICD4ID"       BIGINT REFERENCES "tblICDCodes"("ICDID"),
    ADD COLUMN IF NOT EXISTS "GuaranteeID"  VARCHAR(50),
    ADD COLUMN IF NOT EXISTS "Explanation"  VARCHAR(2000),
    ADD COLUMN IF NOT EXISTS "ClaimAdminID" BIGINT REFERENCES "tblClaimAdmin"("ClaimAdminID");

-- Link existing tblClaimItems / tblClaimServices rows to the lookup tables.
-- (They were free-text before; backfill by code-match.)
ALTER TABLE "tblClaimItems"
    ADD COLUMN IF NOT EXISTS "ItemID" BIGINT REFERENCES "tblItems"("ItemID");
UPDATE "tblClaimItems" ci
SET    "ItemID" = it."ItemID"
FROM   "tblItems" it
WHERE  ci."ItemCode" = it."ItemCode" AND ci."ItemID" IS NULL;

ALTER TABLE "tblClaimServices"
    ADD COLUMN IF NOT EXISTS "ServiceID" BIGINT REFERENCES "tblServices"("ServiceID");
UPDATE "tblClaimServices" cs
SET    "ServiceID" = s."ServiceID"
FROM   "tblServices" s
WHERE  cs."ServiceCode" = s."ServiceCode" AND cs."ServiceID" IS NULL;
