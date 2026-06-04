-- Dev seed data. Two users so you can verify both supported hash formats:
--   admin / admin123       (plaintext fallback — dev only)
--   demo  / demo123        (bcrypt $2a$, the format we'd use in prod)

INSERT INTO "tblUsers" ("LoginName", "LastName", "OtherNames", "StoredPassword") VALUES
    ('admin', 'Administrator', 'System',
     'admin123'),
    ('demo',  'Demo',          'User',
     'bcrypt$$2a$05$FfmsMTdu8wG6Kj29B5cK3usUNeTcUyxY2mz5BcQtiPTDE6z8DlnSi');

INSERT INTO "tblHF" ("HFCode", "HFName") VALUES
    ('HF001', 'Central Hospital'),
    ('HF002', 'Eastern District Clinic'),
    ('HF003', 'Northern Health Post');

INSERT INTO "tblInsuree"
    ("CHFID", "LastName", "OtherNames", "DOB", "Gender", "Phone", "Email", "IsHead", "FamilyID") VALUES
    ('CHF000001', 'Sharma',     'Ram',      '1985-03-12', 'M', '9800000001', 'ram@example.com',     TRUE,  1),
    ('CHF000002', 'Sharma',     'Sita',     '1988-07-22', 'F', '9800000002', 'sita@example.com',    FALSE, 1),
    ('CHF000003', 'Tamang',     'Bikash',   '1992-11-04', 'M', '9800000003', NULL,                  TRUE,  2),
    ('CHF000004', 'Khan',       'Aisha',    '1995-01-30', 'F', '9800000004', 'aisha@example.com',   TRUE,  3),
    ('CHF000005', 'Gurung',     'Nirmal',   '1970-09-18', 'M', '9800000005', NULL,                  TRUE,  4),
    ('CHF000006', 'Gurung',     'Saraswati','1973-05-09', 'F', '9800000006', NULL,                  FALSE, 4),
    ('CHF000007', 'Magar',      'Prakash',  '2001-12-25', 'M', '9800000007', 'prakash@example.com', TRUE,  5),
    ('CHF000008', 'Thapa',      'Anjali',   '1999-02-14', 'F', '9800000008', NULL,                  TRUE,  6);

INSERT INTO "tblClaim"
    ("ClaimCode", "DateClaimed", "DateProcessed", "ClaimStatus", "Claimed", "Approved", "ReviewStatus", "HFID", "InsureeID") VALUES
    ('CL-2025-0001', '2025-11-02', '2025-11-05',  4,  1500.00, 1450.00, 8,    1, 1),
    ('CL-2025-0002', '2025-11-04', '2025-11-08',  4,   780.00,  780.00, 8,    1, 2),
    ('CL-2025-0003', '2025-11-10',  NULL,         1,  3200.00,    NULL, NULL, 2, 3),
    ('CL-2025-0004', '2025-11-12', '2025-11-14',  2,   540.00,    NULL, NULL, 2, 4),
    ('CL-2025-0005', '2025-11-15', '2025-11-18', 16,   900.00,    0.00, NULL, 3, 5),
    ('CL-2025-0006', '2025-11-20',  NULL,         1,  4500.00,    NULL, NULL, 1, 6),
    ('CL-2026-0001', '2026-01-05', '2026-01-09',  4,  2200.00, 2100.00, 8,    2, 7),
    ('CL-2026-0002', '2026-02-11',  NULL,         1,  1100.00,    NULL, NULL, 3, 8);
