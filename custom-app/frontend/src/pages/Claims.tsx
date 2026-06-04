import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { listClaims } from "../api/endpoints";
import { Pagination } from "../components/Pagination";
import { CLAIM_STATUS, CLAIM_STATUS_OPTIONS } from "../lib/claimStatus";
import type { ClaimListFilters } from "../types";

export function Claims() {
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<ClaimListFilters>({});
  const pageSize = 20;

  function patch(p: Partial<ClaimListFilters>) {
    setPage(1);
    setFilters((f) => ({ ...f, ...p }));
  }

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["claims", page, pageSize, filters],
    queryFn: () => listClaims(page, pageSize, filters),
    placeholderData: keepPreviousData,
  });

  return (
    <div>
      <div className="toolbar">
        <h2>Claims</h2>
        <div className="filters">
          <input
            placeholder="Search code or CHFID…"
            value={filters.q ?? ""}
            onChange={(e) => patch({ q: e.target.value })}
          />
          <select
            value={filters.status ?? ""}
            onChange={(e) => patch({ status: e.target.value })}
          >
            <option value="">All statuses</option>
            {CLAIM_STATUS_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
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
          {(filters.q || filters.status || filters.dateFrom || filters.dateTo) && (
            <button className="link" onClick={() => patch({ q: "", status: "", dateFrom: "", dateTo: "" })}>
              Clear
            </button>
          )}
        </div>
      </div>

      {isLoading && <div>Loading…</div>}
      {isError && <div className="error">{(error as Error).message}</div>}

      {data && (
        <>
          <table className="table">
            <thead>
              <tr>
                <th>Code</th>
                <th>Date</th>
                <th>Insuree</th>
                <th>Health facility</th>
                <th>Claimed</th>
                <th>Approved</th>
                <th>Status</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((c) => (
                <tr key={c.claimId}>
                  <td>
                    <Link to={`/claims/${c.claimId}`}>{c.claimCode}</Link>
                  </td>
                  <td>{c.dateClaimed?.slice(0, 10) ?? ""}</td>
                  <td>
                    {c.insureeId ? (
                      <Link to={`/insurees/${c.insureeId}`}>
                        {c.insureeChfId} — {c.insureeFullName}
                      </Link>
                    ) : (
                      <>{c.insureeChfId} — {c.insureeFullName}</>
                    )}
                  </td>
                  <td>{c.hfCode ? `${c.hfCode} — ${c.hfName}` : c.hfName}</td>
                  <td className="num">{c.claimed.toFixed(2)}</td>
                  <td className="num">{c.approved?.toFixed(2) ?? "—"}</td>
                  <td>{CLAIM_STATUS[c.claimStatus] ?? c.claimStatus}</td>
                  <td>
                    <Link to={`/claims/${c.claimId}`}>View →</Link>
                  </td>
                </tr>
              ))}
              {data.items.length === 0 && (
                <tr><td colSpan={8} className="empty">No claims found.</td></tr>
              )}
            </tbody>
          </table>
          <div className="meta">
            {data.total} total · page {data.page} of {data.totalPages || 1}
          </div>
          <Pagination
            page={data.page}
            totalPages={data.totalPages}
            onChange={setPage}
          />
        </>
      )}
    </div>
  );
}
