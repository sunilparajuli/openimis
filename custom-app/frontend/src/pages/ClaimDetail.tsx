import { Link, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { getClaim } from "../api/endpoints";
import { CLAIM_STATUS } from "../lib/claimStatus";
import type { ClaimLine } from "../types";

export function ClaimDetail() {
  const { id: idStr } = useParams();
  const id = Number(idStr);

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["claim", id],
    queryFn: () => getClaim(id),
    enabled: Number.isFinite(id),
  });

  if (isLoading) return <div>Loading…</div>;
  if (isError) return <div className="error">{(error as Error).message}</div>;
  const c = data!;

  const itemsAsked = sum(c.items, "priceAsked");
  const servicesAsked = sum(c.services, "priceAsked");
  const itemsApproved = sum(c.items, "priceApproved");
  const servicesApproved = sum(c.services, "priceApproved");

  return (
    <div className="detail">
      <div className="crumbs">
        <Link to="/claims">← Claims</Link>
      </div>

      <h2>
        Claim {c.claimCode}{" "}
        <span className="muted">({CLAIM_STATUS[c.claimStatus] ?? c.claimStatus})</span>
      </h2>

      <div className="grid two">
        <Field label="Claim code" value={c.claimCode} />
        <Field label="UUID" value={<code className="mono">{c.claimUuid}</code>} />
        <Field label="Date claimed" value={c.dateClaimed?.slice(0, 10) ?? "—"} />
        <Field label="Date processed" value={c.dateProcessed?.slice(0, 10) ?? "—"} />
        <Field label="Status" value={CLAIM_STATUS[c.claimStatus] ?? c.claimStatus} />
        <Field
          label="Review / Feedback"
          value={`${c.reviewStatus ?? "—"} / ${c.feedbackStatus ?? "—"}`}
        />
        <Field
          label="Insuree"
          value={
            <Link to={`/insurees/${c.insureeId}`}>
              {c.insureeChfId} — {c.insureeFullName}
            </Link>
          }
        />
        <Field
          label="Health facility"
          value={c.hfCode ? `${c.hfCode} — ${c.hfName}` : c.hfName}
        />
        <Field label="Claimed total" value={c.claimed.toFixed(2)} />
        <Field label="Approved total" value={c.approved?.toFixed(2) ?? "—"} />
      </div>

      <LinesTable
        title="Items"
        lines={c.items}
        asked={itemsAsked}
        approved={itemsApproved}
      />
      <LinesTable
        title="Services"
        lines={c.services}
        asked={servicesAsked}
        approved={servicesApproved}
      />
    </div>
  );
}

function LinesTable({
  title,
  lines,
  asked,
  approved,
}: {
  title: string;
  lines: ClaimLine[];
  asked: number;
  approved: number;
}) {
  return (
    <div className="section">
      <h3>{title} ({lines.length})</h3>
      <table className="table">
        <thead>
          <tr>
            <th>Code</th>
            <th>Name</th>
            <th className="num">Qty</th>
            <th className="num">Asked</th>
            <th className="num">Approved</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {lines.map((l) => (
            <tr key={l.id}>
              <td>{l.code}</td>
              <td>{l.name}</td>
              <td className="num">{l.qtyProvided}</td>
              <td className="num">{l.priceAsked.toFixed(2)}</td>
              <td className="num">{l.priceApproved?.toFixed(2) ?? "—"}</td>
              <td>{l.status === 16 ? "Rejected" : "Accepted"}</td>
            </tr>
          ))}
          {lines.length === 0 && (
            <tr><td colSpan={6} className="empty">None.</td></tr>
          )}
          {lines.length > 0 && (
            <tr className="total">
              <td colSpan={3} className="num"><strong>Total</strong></td>
              <td className="num"><strong>{asked.toFixed(2)}</strong></td>
              <td className="num"><strong>{approved.toFixed(2)}</strong></td>
              <td></td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

function Field({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="field">
      <div className="field-label">{label}</div>
      <div className="field-value">{value}</div>
    </div>
  );
}

function sum(lines: ClaimLine[], key: "priceAsked" | "priceApproved") {
  return lines.reduce((acc, l) => acc + (l[key] ?? 0), 0);
}
