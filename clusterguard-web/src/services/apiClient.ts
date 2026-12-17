// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { useAuth } from "../stores/useAuthStore";
export async function api<T>(path: string, body?: object): Promise<T> {
  const { token, set } = useAuth.getState();
  const r = await fetch("/api/v1" + path, {
    method: body ? "POST" : "GET",
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    body: body && JSON.stringify(body),
  });
  if (r.status === 401) set({ token: "", permissions: [] });
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}
