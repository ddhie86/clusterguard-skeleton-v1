import type { ReactNode } from "react";
// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { useAuth } from "../../stores/useAuthStore";
export function Can({ perform, children }: { perform: string; children: ReactNode }) {
  return useAuth((s) => s.permissions.includes(perform)) ? <>{children}</> : null;
}
