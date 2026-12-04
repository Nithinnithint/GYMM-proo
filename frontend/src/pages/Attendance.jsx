
import { useEffect, useState } from "react";
import api from "../api";

export default function Attendance() {
  const [members, setMembers] = useState([]);
  const [attendance, setAttendance] = useState([]);
  const [memberId, setMemberId] = useState("");
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  // Load members and attendance history
  async function loadData() {
    try {
      setError("");

      const [m, a] = await Promise.all([
        api.get("/members"),
        api.get("/attendance"),
      ]);

      setMembers(m.data);
      setAttendance(a.data);
    } catch (err) {
      console.error("Loading error:", err.response?.data || err.message);
      setError("Unable to load attendance");
    }
  }

  useEffect(() => {
    loadData();
  }, []);

  // Mark member attendance
  async function markAttendance(e) {
    e.preventDefault();

    setMessage("");
    setError("");

    if (!memberId) {
      setError("Please select a member");
      return;
    }

    try {
      const response = await api.post("/attendance/checkin", {
        member_id: Number(memberId),
      });

      setMessage(
        response.data.message || "Attendance marked successfully!"
      );

      setMemberId("");

      // Refresh attendance history
      await loadData();

    } catch (err) {
      console.error(
        "Attendance error:",
        err.response?.data || err.message
      );

      setError(
        err.response?.data?.error || "Unable to mark attendance"
      );
    }
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>Attendance</h1>
          <p>Record and view daily gym attendance</p>
        </div>
      </div>

      {message && (
        <div className="success-message">{message}</div>
      )}

      {error && (
        <div className="error-message">{error}</div>
      )}

      <form
        className="content-card attendance-form"
        onSubmit={markAttendance}
      >
        <h3>Mark Attendance</h3>

        <select
          value={memberId}
          onChange={(e) => setMemberId(e.target.value)}
          required
        >
          <option value="">Select member</option>

          {members.map((member) => (
            <option key={member.id} value={member.id}>
              {member.name}
            </option>
          ))}
        </select>

        <button type="submit" className="primary-button">
          Mark Present
        </button>
      </form>

      <div className="content-card table-card">
        <h3>Attendance History</h3>

        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Member Name</th>
                <th>Check-in Time</th>
              </tr>
            </thead>

            <tbody>
              {attendance.map((item) => (
                <tr key={item.id}>
                  <td>{item.id}</td>
                  <td>{item.member}</td>
                  <td>
                    {new Date(item.check_in).toLocaleString()}
                  </td>
                </tr>
              ))}

              {attendance.length === 0 && (
                <tr>
                  <td colSpan="3" className="empty-row">
                    No attendance records
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </section>
  );
}
