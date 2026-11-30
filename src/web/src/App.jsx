import { useState } from "react";
import { Routes, Route, Navigate } from "react-router-dom";
import Auth from "../components/auth/auth.tsx";
import Dashboard from "../components/dashboard/Dashboard.tsx"

export default function App() {
  const [isAuth, setIsAuth] = useState(false);

  return (
    <Routes>
      <Route
        path="/login"
        element={<Auth isAuth={isAuth} onLoginSuccess={() => setIsAuth(true)} />}
      />

      <Route
        path="/dashboard"
        element={
          isAuth ? (
            <Dashboard onLogout={() => setIsAuth(false)} />
          ) : (
            <Navigate to="/login" replace />
          )
        }
      />

      {/* Redirect "/" and any unknown URL to "/dashboard" (which sends unauthenticated users to "/login") */}
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
