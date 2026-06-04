import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { listInsurees } from "../api/endpoints";
import { Pagination } from "../components/Pagination";
import type { InsureeListFilters } from "../types";

export function Insurees() {
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<InsureeListFilters>({});
  const pageSize = 20;

  function patch(p: Partial<InsureeListFilters>) {
    setPage(1);
    setFilters((f) => ({ ...f, ...p }));
  }

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["insurees", page, pageSize, filters],
    queryFn: () => listInsurees(page, pageSize, filters),
    placeholderData: keepPreviousData,
  });

  return (
    <div>
      <div className="toolbar">
        <h2>Insurees</h2>
        <div className="filters">
          <input
            placeholder="Search CHFID or name…"
            value={filters.q ?? ""}
            onChange={(e) => patch({ q: e.target.value })}
          />
          <select
            value={filters.gender ?? ""}
            onChange={(e) =>
              patch({ gender: e.target.value as InsureeListFilters["gender"] })
            }
          >
            <option value="">All genders</option>
            <option value="M">Male</option>
            <option value="F">Female</option>
          </select>
          <select
            value={filters.isHead ?? ""}
            onChange={(e) =>
              patch({ isHead: e.target.value as InsureeListFilters["isHead"] })
            }
          >
            <option value="">Head &amp; members</option>
            <option value="true">Head of family</option>
            <option value="false">Family members</option>
          </select>
          {(filters.q || filters.gender || filters.isHead) && (
            <button className="link" onClick={() => patch({ q: "", gender: "", isHead: "" })}>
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
                <th>CHFID</th>
                <th>Name</th>
                <th>DOB</th>
                <th>Gender</th>
                <th>Phone</th>
                <th>Head</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((i) => (
                <tr key={i.insureeId}>
                  <td>
                    <Link to={`/insurees/${i.insureeId}`}>{i.chfId}</Link>
                  </td>
                  <td>{i.lastName} {i.otherNames}</td>
                  <td>{i.dob?.slice(0, 10) ?? ""}</td>
                  <td>{i.gender}</td>
                  <td>{i.phone}</td>
                  <td>{i.isHead ? "Yes" : ""}</td>
                  <td>
                    <Link to={`/insurees/${i.insureeId}`}>View →</Link>
                  </td>
                </tr>
              ))}
              {data.items.length === 0 && (
                <tr><td colSpan={7} className="empty">No insurees found.</td></tr>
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
