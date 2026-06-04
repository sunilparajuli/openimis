import { api, setToken } from "./client";
import type {
  User,
  Insuree,
  Claim,
  ClaimDetail,
  ClaimListFilters,
  InsureeListFilters,
  Page,
} from "../types";

export async function login(username: string, password: string) {
  const res = await api<{ token: string; user: User }>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password }),
  });
  setToken(res.token);
  return res.user;
}

export function me() {
  return api<User>("/me");
}

function qs(params: Record<string, string | number | undefined>) {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== "" && v !== null) sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : "";
}

// --- Insurees ---

export function listInsurees(
  page: number,
  pageSize: number,
  filters: InsureeListFilters = {}
) {
  return api<Page<Insuree>>(
    `/insurees${qs({ page, pageSize, ...filters })}`
  );
}

export function getInsuree(id: number) {
  return api<Insuree>(`/insurees/${id}`);
}

export function listInsureeClaims(
  insureeId: number,
  page: number,
  pageSize: number,
  filters: ClaimListFilters = {}
) {
  return api<Page<Claim>>(
    `/insurees/${insureeId}/claims${qs({ page, pageSize, ...filters })}`
  );
}

// --- Claims ---

export function listClaims(
  page: number,
  pageSize: number,
  filters: ClaimListFilters = {}
) {
  return api<Page<Claim>>(`/claims${qs({ page, pageSize, ...filters })}`);
}

export function getClaim(id: number) {
  return api<ClaimDetail>(`/claims/${id}`);
}
