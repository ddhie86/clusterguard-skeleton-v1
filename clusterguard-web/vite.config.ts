// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tw from "@tailwindcss/vite";
export default defineConfig({ plugins: [react(), tw()], server: { proxy: { "/api": "http://localhost:8080" } } });
