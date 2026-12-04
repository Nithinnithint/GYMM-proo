import { NavLink, useNavigate } from "react-router-dom";
import {
  LayoutDashboard, Users, CreditCard,
  CalendarCheck, BarChart3, LogOut, Dumbbell
} from "lucide-react";

export default function Sidebar() {
  const navigate = useNavigate();

  function logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    navigate("/login");
  }

  const links = [
    { to: "/", label: "Dashboard", icon: LayoutDashboard },
    { to: "/members", label: "Members", icon: Users },
    { to: "/membership", label: "Membership", icon: CreditCard },
    { to: "/attendance", label: "Attendance", icon: CalendarCheck },
    { to: "/reports", label: "Reports", icon: BarChart3 },
  ];

  return (
    <aside className="sidebar">
      <div className="brand">
        <Dumbbell size={30} />
        <span>GymPro</span>
      </div>

      <p className="menu-label">MAIN MENU</p>

      <nav>
        {links.map((link) => {
          const Icon = link.icon;

          return (
            <NavLink
              key={link.to}
              to={link.to}
              end={link.to === "/"}
              className={({ isActive }) =>
                isActive ? "nav-link active" : "nav-link"
              }
            >
              <Icon size={19} />
              {link.label}
            </NavLink>
          );
        })}
      </nav>

      <button className="logout-button" onClick={logout}>
        <LogOut size={19} /> Logout
      </button>
    </aside>
  );
}