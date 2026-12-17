// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { BrowserRouter, Routes, Route, NavLink } from "react-router-dom";
import { useAuth } from "../stores/useAuthStore";
import { Can } from "../components/guards/Can";
import { LoginForm } from "../features/auth/LoginForm";
import { ActivityLogList } from "../features/cctv/ActivityLogList";
import { GateRemoteControl } from "../features/iot/GateRemoteControl";
import { RumahSaya } from "../features/rumah-saya/RumahSaya";

const Soon = ({ title }: { title: string }) => <h1 className="text-xl font-bold">{title}: coming soon</h1>;
const pages = [
  { path: "/", name: "Home", el: <Soon title="Home" /> },
  { path: "/cctv", name: "CCTV", perm: "cctv:view", el: <ActivityLogList /> },
  { path: "/gerbang", name: "Gerbang & Lampu", perm: "iot:control", el: <GateRemoteControl /> },
  { path: "/rumah-saya", name: "My Household", perm: "household:self_manage", el: <RumahSaya /> },
  { path: "/wifi", name: "Free WiFi", el: <Soon title="Free WiFi" /> },
  { path: "/komunitas", name: "Community", el: <Soon title="Community" /> },
  { path: "/admin", name: "Admin", perm: "rbac:manage", el: <Soon title="Admin" /> },
];

export function Router() {
  if (!useAuth((s) => s.token)) return <LoginForm />;
  return (
    <BrowserRouter>
      <nav className="flex flex-wrap gap-4 bg-teal-950 p-4 text-white">
        {pages.map((p) => {
          const link = <NavLink key={p.path} to={p.path}>{p.name}</NavLink>;
          return p.perm ? <Can key={p.path} perform={p.perm}>{link}</Can> : link;
        })}
      </nav>
      <main className="mx-auto max-w-3xl p-4">
        <Routes>
          {pages.map((p) => (
            <Route key={p.path} path={p.path} element={p.perm ? <Can perform={p.perm}>{p.el}</Can> : p.el} />
          ))}
        </Routes>
      </main>
    </BrowserRouter>
  );
}
