package models

import "time"

type User struct {
	UserID     int64    `json:"userId"`
	LoginName  string   `json:"loginName"`
	LastName   string   `json:"lastName"`
	OtherNames string   `json:"otherNames"`
	Roles      []string `json:"roles,omitempty"`
	Rights     []int    `json:"rights,omitempty"`
}

// Lookup row (used by /items, /services, /diagnoses, /claim-admins, /health-facilities).
type Lookup struct {
	ID    int64    `json:"id"`
	Code  string   `json:"code"`
	Name  string   `json:"name"`
	Price *float64 `json:"price,omitempty"`
	Extra string   `json:"extra,omitempty"`
}

// Payload for POST /claims.
type ClaimCreate struct {
	ClaimCode    string             `json:"claimCode"`
	HFID         int64              `json:"hfId"`
	InsureeID    int64              `json:"insureeId"`
	ClaimAdminID *int64             `json:"claimAdminId,omitempty"`
	DateClaimed  string             `json:"dateClaimed"`
	DateFrom     string             `json:"dateFrom"`
	DateTo       *string            `json:"dateTo,omitempty"`
	VisitType    string             `json:"visitType"`
	ICDID        int64              `json:"icdId"`
	ICD1ID       *int64             `json:"icd1Id,omitempty"`
	ICD2ID       *int64             `json:"icd2Id,omitempty"`
	ICD3ID       *int64             `json:"icd3Id,omitempty"`
	ICD4ID       *int64             `json:"icd4Id,omitempty"`
	GuaranteeID  string             `json:"guaranteeId,omitempty"`
	Explanation  string             `json:"explanation,omitempty"`
	Items        []ClaimLineCreate  `json:"items"`
	Services     []ClaimLineCreate  `json:"services"`
}

type ClaimLineCreate struct {
	LookupID    int64   `json:"lookupId"`     // tblItems.ItemID or tblServices.ServiceID
	QtyProvided float64 `json:"qtyProvided"`
	PriceAsked  float64 `json:"priceAsked"`
	Explanation string  `json:"explanation,omitempty"`
}

type Insuree struct {
	InsureeID  int64      `json:"insureeId"`
	CHFID      string     `json:"chfId"`
	LastName   string     `json:"lastName"`
	OtherNames string     `json:"otherNames"`
	DOB        *time.Time `json:"dob,omitempty"`
	Gender     string     `json:"gender,omitempty"`
	Phone      string     `json:"phone,omitempty"`
	Email      string     `json:"email,omitempty"`
	IsHead     bool       `json:"isHead"`
	FamilyID   *int64     `json:"familyId,omitempty"`
}

type Claim struct {
	ClaimID         int64      `json:"claimId"`
	ClaimUUID       string     `json:"claimUuid"`
	ClaimCode       string     `json:"claimCode"`
	DateClaimed     *time.Time `json:"dateClaimed,omitempty"`
	DateProcessed   *time.Time `json:"dateProcessed,omitempty"`
	ClaimStatus     int        `json:"claimStatus"`
	Claimed         float64    `json:"claimed"`
	Approved        *float64   `json:"approved,omitempty"`
	ReviewStatus    *int       `json:"reviewStatus,omitempty"`
	FeedbackStatus  *int       `json:"feedbackStatus,omitempty"`
	HFID            int64      `json:"hfId"`
	HFCode          string     `json:"hfCode,omitempty"`
	HFName          string     `json:"hfName,omitempty"`
	InsureeID       int64      `json:"insureeId"`
	InsureeCHFID    string     `json:"insureeChfId,omitempty"`
	InsureeFullName string     `json:"insureeFullName,omitempty"`
}

type ClaimLine struct {
	ID            int64    `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	QtyProvided   float64  `json:"qtyProvided"`
	PriceAsked    float64  `json:"priceAsked"`
	PriceApproved *float64 `json:"priceApproved,omitempty"`
	Status        int      `json:"status"`
}

type ClaimDetail struct {
	Claim
	Items    []ClaimLine `json:"items"`
	Services []ClaimLine `json:"services"`
}

type Page[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalPages int `json:"totalPages"`
}
