// openIMIS claim status legend (subset). Numeric values match the DB.
export const CLAIM_STATUS: Record<number, string> = {
  1: "Entered",
  2: "Checked",
  4: "Processed",
  8: "Valuated",
  16: "Rejected",
};

export const CLAIM_STATUS_OPTIONS = Object.entries(CLAIM_STATUS).map(
  ([v, label]) => ({ value: v, label: `${label} (${v})` })
);
