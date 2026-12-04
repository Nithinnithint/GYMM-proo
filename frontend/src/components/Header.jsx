export default function Header() {
  const user = JSON.parse(localStorage.getItem("user") || "{}");

  return (
    <header className="top-header">
      <div>
        <h2>Gym Management</h2>
        <p>Manage your gym activities in one place</p>
      </div>

      <div className="profile">
        <div className="avatar">
          {(user.name || "A").charAt(0).toUpperCase()}
        </div>
        <span>{user.name || "Admin"}</span>
      </div>
    </header>
  );
}