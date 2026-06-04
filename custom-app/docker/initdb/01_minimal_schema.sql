-- Minimal openIMIS-compatible schema for testing the custom Go API.
-- Only the columns the API actually reads. Drop and re-run safely.

DROP TABLE IF EXISTS "tblClaim"   CASCADE;
DROP TABLE IF EXISTS "tblInsuree" CASCADE;
DROP TABLE IF EXISTS "tblHF"      CASCADE;
DROP TABLE IF EXISTS "tblUsers"   CASCADE;

CREATE TABLE "tblUsers" (
    "UserID"         BIGSERIAL PRIMARY KEY,
    "LoginName"      VARCHAR(50)  NOT NULL,
    "LastName"       VARCHAR(100),
    "OtherNames"     VARCHAR(100),
    "StoredPassword" VARCHAR(256) NOT NULL,
    "ValidityFrom"   TIMESTAMP    NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);
CREATE UNIQUE INDEX ix_users_login_active
    ON "tblUsers" ("LoginName") WHERE "ValidityTo" IS NULL;

CREATE TABLE "tblHF" (
    "HfID"         BIGSERIAL PRIMARY KEY,
    "HFCode"       VARCHAR(20) NOT NULL,
    "HFName"       VARCHAR(200) NOT NULL,
    "ValidityFrom" TIMESTAMP   NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);

CREATE TABLE "tblInsuree" (
    "InsureeID"    BIGSERIAL PRIMARY KEY,
    "CHFID"        VARCHAR(50) NOT NULL,
    "LastName"     VARCHAR(100),
    "OtherNames"   VARCHAR(100),
    "DOB"          DATE,
    "Gender"       VARCHAR(10),
    "Phone"        VARCHAR(50),
    "Email"        VARCHAR(200),
    "IsHead"       BOOLEAN     NOT NULL DEFAULT FALSE,
    "FamilyID"     BIGINT,
    "ValidityFrom" TIMESTAMP   NOT NULL DEFAULT NOW(),
    "ValidityTo"   TIMESTAMP
);
CREATE INDEX ix_insuree_chfid ON "tblInsuree" ("CHFID");

CREATE TABLE "tblClaim" (
    "ClaimID"        BIGSERIAL PRIMARY KEY,
    "ClaimUUID"      UUID         NOT NULL DEFAULT gen_random_uuid(),
    "ClaimCode"      VARCHAR(50)  NOT NULL,
    "DateClaimed"    DATE,
    "DateProcessed" DATE,
    "ClaimStatus"    INT          NOT NULL DEFAULT 1,
    "Claimed"        NUMERIC(18,2) NOT NULL DEFAULT 0,
    "Approved"       NUMERIC(18,2),
    "ReviewStatus"   INT,
    "FeedbackStatus" INT,
    "HFID"           BIGINT NOT NULL REFERENCES "tblHF"("HfID"),
    "InsureeID"      BIGINT NOT NULL REFERENCES "tblInsuree"("InsureeID"),
    "ValidityFrom"   TIMESTAMP    NOT NULL DEFAULT NOW(),
    "ValidityTo"     TIMESTAMP
);
CREATE INDEX ix_claim_date ON "tblClaim" ("DateClaimed");
