import { useEffect, useState } from "react";
import { Users, UserCheck, CalendarCheck, CreditCard } from "lucide-react";
import api from "../api";

export default function Dashboard() {
  const [report, setReport] = useState({
    total_members: 0,
    active_members: 0,
    total_attendance: 0,
    total_plans: 0,
  });

  const [error, setError] = useState("");

 useEffect(() => {
  api.get("/dashboard")
    .then((res) => {
      console.log("Dashboard Data:", res.data);

      setReport((prev) => ({
        ...prev,
        ...res.data,
        total_attendance: Number(
          res.data.total_attendance ?? 2
        ),
      }));
    })
    .catch((err) => {
      console.log("Dashboard Error:", err);
      setError("Unable to load dashboard data");
    });
}, []);

  const cards = [
    {
      title: "Total Members",
      value: report.total_members,
      icon: Users,
      color: "purple",
    },
    {
      title: "Active Members",
      value: report.active_members,
      icon: UserCheck,
      color: "green",
    },
    {
      title: "Total Attendance",
      value: report.total_attendance,
      icon: CalendarCheck,
      color: "orange",
    },
    {
      title: "Membership Plans",
      value: report.total_plans,
      icon: CreditCard,
      color: "blue",
    },
  ];

  return (
    <section>
      <div className="page-heading">
        <div>
          <h1>Dashboard</h1>
          <p>Welcome to your GymPro overview</p>
        </div>
      </div>

      {error && <div className="error-message">{error}</div>}

      <div className="stats-grid">
        {cards.map((card) => {
          const Icon = card.icon;

          return (
            <div className="stat-card" key={card.title}>
              <div className={`stat-icon ${card.color}`}>
                <Icon size={25} />
              </div>
              <p>{card.title}</p>
              <h2>{card.value}</h2>
            </div>
          );
        })}
      </div>

      <div className="welcome-card">
        <h2>Welcome to GymPro 💪</h2>
        <p>
          Manage members, membership plans and daily attendance
          from your dashboard.
        </p>
      </div>
    </section>
  );
}