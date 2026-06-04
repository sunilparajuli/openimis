import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { getInsuree, listInsureeClaims } from "../api/endpoints";
import { Pagination } from "../components/Pagination";
import { CLAIM_STATUS, CLAIM_STATUS_OPTIONS } from "../lib/claimStatus";
import type { ClaimListFilters } from "../types";

export function InsureeDetail() {
  const { id: idStr } = useParams();
  const id = Number(idStr);

  const insureeQ = useQuery({
    queryKey: ["insuree", id],
    queryFn: () => getInsuree(id),
    enabled: Number.isFinite(id),
  });

  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<ClaimListFilters>({});
  const pageSize = 10;

  function patch(p: Partial<ClaimListFilters>) {
    setPage(1);
    setFilters((f) => ({ ...f, ...p }));
  }

  const claimsQ = useQuery({
    queryKey: ["insuree-claims", id, page, pageSize, filters],
    queryFn: () => listInsureeClaims(id, page, pageSize, filters),
    enabled: Number.isFinite(id),
    placeholderData: keepPreviousData,
  });

  if (insureeQ.isLoading) return <div>Loading…</div>;
  if (insureeQ.isError)
    return <div className="error">{(insureeQ.error as Error).message}</div>;
  const ins = insureeQ.data!;

  return (
    <div className="detail">
      <div className="crumbs">
        <Link to="/insurees">← Insurees</Link>
      </div>

      <h2>
        {ins.lastName} {ins.otherNames}{" "}
        <span className="muted">({ins.chfId})</span>
      </h2>

      <div className="grid two">
        <Field label="CHFID" value={ins.chfId} />
        <Field label="Family ID" value={ins.familyId ?? "—"} />
        <Field label="Gender" value={ins.gender || "—"} />
        <Field label="Date of birth" value={ins.dob?.slice(0, 10) ?? "—"} />
        <Field label="Phone" value={ins.phone || "—"} />
        <Field label="Email" value={ins.email || "—"} />
        <Field label="Head of family" value={ins.isHead ? "Yes" : "No"} />
      </div>

      <div className="section">
        <div className="toolbar">
          <h3>Claims for this insuree</h3>
          <div className="filters">
            <select
              value={filters.status ?? ""}
              onChange={(e) => patch({ status: e.target.value })}
            >
              <option value="">All statuses</option>
              {CLAIM_STATUS_OPTIONS.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
            <label className="datelbl">
              From
              <input
                type="date"
                value={filters.dateFrom ?? ""}
                onChange={(e) => patch({ dateFrom: e.target.value })}
              />
            </label>
            <label className="datelbl">
              To
              <input
                type="date"
                value={filters.dateTo ?? ""}
                onChange={(e) => patch({ dateTo: e.target.value })}
              />
            </label>
            {(filters.status || filters.dateFrom || filters.dateTo) && (
              <button
                className="link"
                onClick={() => patch({ status: "", dateFrom: "", dateTo: "" })}
              >
                Clear
              </button>
            )}
          </div>
        </div>

        {claimsQ.isLoading && <div>Loading…</div>}
        {claimsQ.isError && (
          <div className="error">{(claimsQ.error as Error).message}</div>
        )}

        {claimsQ.data && (
          <>
            <table className="table">
              <thead>
                <tr>
                  <th>Code</th>
                  <th>Date</th>
                  <th>Health facility</th>
                  <th>Claimed</th>
                  <th>Approved</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {claimsQ.data.items.map((c) => (
                  <tr key={c.claimId}>
                    <td>
                      <Link to={`/claims/${c.claimId}`}>{c.claimCode}</Link>
                    </td>
                    <td>{c.dateClaimed?.slice(0, 10) ?? ""}</td>
                    <td>{c.hfCode ? `${c.hfCode} — ${c.hfName}` : c.hfName}</td>
                    <td className="num">{c.claimed.toFixed(2)}</td>
                    <td className="num">{c.approved?.toFixed(2) ?? "—"}</td>
                    <td>{CLAIM_STATUS[c.claimStatus] ?? c.claimStatus}</td>
                  </tr>
                ))}
                {claimsQ.data.items.length === 0 && (
                  <tr>
                    <td colSpan={6} className="empty">
                      No claims match this filter.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
            <div className="meta">
              {claimsQ.data.total} total · page {claimsQ.data.page} of{" "}
              {claimsQ.data.totalPages || 1}
            </div>
            <Pagination
              page={claimsQ.data.page}
              totalPages={claimsQ.data.totalPages}
              onChange={setPage}
            />
          </>
        )}
      </div>
    </div>
  );
}

function Field({
  label,
  value,
}: {
  label: string;
  value: React.ReactNode;
}) {
  return (
    <div className="field">
      <div className="field-label">{label}</div>
      <div className="field-value">{value}</div>
    </div>
  );
}
