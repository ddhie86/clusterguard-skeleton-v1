// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { create } from "zustand";
import { persist } from "zustand/middleware";
type Auth = { token: string; permissions: string[]; set: (v: { token: string; permissions: string[] }) => void };
export const useAuth = create<Auth>()(persist((set) => ({ token: "", permissions: [], set: (v) => set(v) }), { name: "cg-auth" }));
