import { useEffect, useState } from "react";
import api from "../api";

export default function Reports() {
  const [report, setReport] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.get("/reports")
      .then((res) => setReport(res.data))
      .catch(() => setError("Unable to load reports"));
  }, []);

  if (error) return <div className="error-message">{error}</div>;
  if (!report) return <p>Loading reports...</p>;

  const items = [
    ["Total Members", report.total_members],
    ["Active Members", report.active_members],
    ["Total Attendance Records", report.total_attendance],
    ["Membership Plans", report.total_plans],
  ];

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>Reports</h1>
          <p>Overview of your gym data</p>
        </div>
      </div>

      <div className="stats-grid">
        {items.map(([label, value]) => (
          <div className="stat-card" key={label}>
            <p>{label}</p>
            <h2>{value}</h2>
          </div>
        ))}
      </div>
    </section>
  );
}