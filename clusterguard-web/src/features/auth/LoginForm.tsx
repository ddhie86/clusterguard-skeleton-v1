// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { useState, FormEvent } from "react";
import { api } from "../../services/apiClient";
import { useAuth } from "../../stores/useAuthStore";
export function LoginForm() {
  const [error, setError] = useState("");
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    try { useAuth.getState().set(await api("/auth/login", Object.fromEntries(new FormData(e.currentTarget)))); }
    catch (err) { setError((err as Error).message); }
  }
  return (
    <form onSubmit={submit} className="mx-auto mt-24 flex max-w-sm flex-col gap-3 p-4">
      <h1 className="text-2xl font-bold">ClusterGuard Resident Portal</h1>
      <input name="email" type="email" required placeholder="Email" className="rounded bg-white p-3" />
      <input name="password" type="password" required placeholder="Password" className="rounded bg-white p-3" />
      <button className="rounded bg-teal-800 p-3 text-white">Sign in</button>
      <p role="alert">{error}</p>
    </form>
  );
}
