export interface User {
  userId: number;
  loginName: string;
  lastName: string;
  otherNames: string;
}

export interface Insuree {
  insureeId: number;
  chfId: string;
  lastName: string;
  otherNames: string;
  dob?: string;
  gender?: string;
  phone?: string;
  email?: string;
  isHead: boolean;
  familyId?: number;
}

export interface Claim {
  claimId: number;
  claimUuid: string;
  claimCode: string;
  dateClaimed?: string;
  dateProcessed?: string;
  claimStatus: number;
  claimed: number;
  approved?: number;
  reviewStatus?: number;
  feedbackStatus?: number;
  hfId: number;
  hfCode?: string;
  hfName?: string;
  insureeId: number;
  insureeChfId?: string;
  insureeFullName?: string;
}

export interface ClaimLine {
  id: number;
  code: string;
  name: string;
  qtyProvided: number;
  priceAsked: number;
  priceApproved?: number;
  status: number;
}

export interface ClaimDetail extends Claim {
  items: ClaimLine[];
  services: ClaimLine[];
}

export interface InsureeListFilters {
  q?: string;
  gender?: "M" | "F" | "";
  isHead?: "true" | "false" | "";
}

export interface ClaimListFilters {
  q?: string;
  status?: string;
  dateFrom?: string;
  dateTo?: string;
}

export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}
