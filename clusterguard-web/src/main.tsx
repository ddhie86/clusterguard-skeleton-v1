// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "./app/queryClient";
import { Router } from "./app/router";
import "./index.css";
createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={queryClient}><Router /></QueryClientProvider>
);
