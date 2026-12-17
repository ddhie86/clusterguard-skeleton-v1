// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { useMutation } from "@tanstack/react-query";
import { api } from "../../services/apiClient";
export function GateRemoteControl() {
  const m = useMutation({ mutationFn: (command: string) => api("/iot/devices/gate-main/command", { command }) });
  return (
    <div className="flex flex-col gap-3">
      {[["OPEN", "Open gate"], ["CLOSE", "Close gate"]].map(([c, label]) => (
        <button key={c} disabled={m.isPending} onClick={() => confirm(label + "?") && m.mutate(c)} className="rounded bg-teal-800 p-4 text-white">{label}</button>
      ))}
      <p role="status">{m.error ? "Command failed. Check the Edge connection." : m.isSuccess ? "Command sent." : ""}</p>
    </div>
  );
}
