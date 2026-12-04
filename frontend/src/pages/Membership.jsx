import { useEffect, useState } from "react";
import api from "../api";

export default function Membership() {
  const [plans, setPlans] = useState([]);
  const [members, setMembers] = useState([]);
  const [memberships, setMemberships] = useState([]);
  const [error, setError] = useState("");

  const [planForm, setPlanForm] = useState({
    name: "",
    duration_days: 30,
    price: "",
  });

  const [membershipForm, setMembershipForm] = useState({
    member_id: "",
    plan_id: "",
    start_date: "",
    end_date: "",
  });

  async function loadData() {
    try {
      const [p, m, ms] = await Promise.all([
        api.get("/plans"),
        api.get("/members"),
        api.get("/memberships"),
      ]);

      setPlans(p.data);
      setMembers(m.data);
      setMemberships(ms.data);
    } catch {
      setError("Unable to load membership data");
    }
  }

  useEffect(() => {
    loadData();
  }, []);

  async function addPlan(e) {
    e.preventDefault();
    setError("");

    try {
      await api.post("/plans", {
        ...planForm,
        duration_days: Number(planForm.duration_days),
        price: Number(planForm.price),
      });

      setPlanForm({ name: "", duration_days: 30, price: "" });
      loadData();
    } catch (err) {
      setError(err.response?.data?.error || "Unable to create plan");
    }
  }

  async function assignMembership(e) {
    e.preventDefault();
    setError("");

    try {
      await api.post("/memberships", {
        ...membershipForm,
        member_id: Number(membershipForm.member_id),
        plan_id: Number(membershipForm.plan_id),
      });

      setMembershipForm({
        member_id: "",
        plan_id: "",
        start_date: "",
        end_date: "",
      });

      loadData();
    } catch (err) {
      setError(err.response?.data?.error || "Unable to assign membership");
    }
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>Membership</h1>
          <p>Create plans and assign them to members</p>
        </div>
      </div>

      {error && <div className="error-message">{error}</div>}

      <div className="two-column">
        <form className="content-card" onSubmit={addPlan}>
          <h3>Create Membership Plan</h3>

          <label>Plan Name</label>
          <input
            placeholder="Monthly / Quarterly / Yearly"
            value={planForm.name}
            onChange={(e) => setPlanForm({ ...planForm, name: e.target.value })}
            required
          />

          <label>Duration (days)</label>
          <input
            type="number"
            min="1"
            value={planForm.duration_days}
            onChange={(e) => setPlanForm({ ...planForm, duration_days: e.target.value })}
            required
          />

          <label>Price (₹)</label>
          <input
            type="number"
            min="0"
            step="0.01"
            value={planForm.price}
            onChange={(e) => setPlanForm({ ...planForm, price: e.target.value })}
            required
          />

          <button className="primary-button">Create Plan</button>
        </form>

        <form className="content-card" onSubmit={assignMembership}>
          <h3>Assign Membership</h3>

          <label>Select Member</label>
          <select
            value={membershipForm.member_id}
            onChange={(e) => setMembershipForm({ ...membershipForm, member_id: e.target.value })}
            required
          >
            <option value="">Choose member</option>
            {members.map((m) => (
              <option key={m.id} value={m.id}>{m.name}</option>
            ))}
          </select>

          <label>Select Plan</label>
          <select
            value={membershipForm.plan_id}
            onChange={(e) => setMembershipForm({ ...membershipForm, plan_id: e.target.value })}
            required
          >
            <option value="">Choose plan</option>
            {plans.map((p) => (
              <option key={p.id} value={p.id}>{p.name} - ₹{p.price}</option>
            ))}
          </select>

          <label>Start Date</label>
          <input
            type="date"
            value={membershipForm.start_date}
            onChange={(e) => setMembershipForm({ ...membershipForm, start_date: e.target.value })}
            required
          />

          <label>End Date</label>
          <input
            type="date"
            value={membershipForm.end_date}
            onChange={(e) => setMembershipForm({ ...membershipForm, end_date: e.target.value })}
            required
          />

          <button className="primary-button">Assign Membership</button>
        </form>
      </div>

      <div className="content-card table-card">
        <h3>Available Plans</h3>
        <div className="plan-grid">
          {plans.map((plan) => (
            <div className="plan-card" key={plan.id}>
              <h3>{plan.name}</h3>
              <h2>₹{plan.price}</h2>
              <p>{plan.duration_days} days</p>
            </div>
          ))}
          {plans.length === 0 && <p>No plans created yet.</p>}
        </div>
      </div>

      <div className="content-card table-card">
        <h3>Assigned Memberships</h3>
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>Member</th>
                <th>Plan</th>
                <th>Start Date</th>
                <th>End Date</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {memberships.map((m) => (
                <tr key={m.id}>
                  <td>{m.member_name}</td>
<td>{m.plan_name}</td>
                  <td>{String(m.start_date).slice(0, 10)}</td>
                  <td>{String(m.end_date).slice(0, 10)}</td>
                  <td><span className="status">{m.status}</span></td>
                </tr>
              ))}
              {memberships.length === 0 && (
                <tr><td colSpan="5" className="empty-row">No memberships assigned</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </section>
  );
}