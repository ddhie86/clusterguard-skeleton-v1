// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { useQuery } from "@tanstack/react-query";
import { api } from "../../services/apiClient";
type Activity = { id: number; spot: string; label: string; recordedAt: string };
export function ActivityLogList() {
  const { data, error } = useQuery({ queryKey: ["activities"], queryFn: () => api<Activity[]>("/cctv/activities") });
  if (error) return <p role="alert">{error.message}</p>;
  if (!data) return <p>Loading...</p>;
  if (!data.length) return <p>No activity has been recorded.</p>;
  return <ul className="divide-y">{data.map((a) => <li key={a.id} className="py-3"><b>{a.label}</b>, {a.spot}, {new Date(a.recordedAt).toLocaleString("en-US")}</li>)}</ul>;
}
