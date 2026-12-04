import { Link } from "react-router-dom";

export default function Navbar() {
  return (
    <nav className="public-navbar">
      <Link to="/login" className="brand">
        GymPro
      </Link>

      <div>
        <Link to="/login">Login</Link>
        <Link to="/register">Register</Link>
      </div>
    </nav>
  );
}