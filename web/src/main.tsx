import "./styles/index.css";
import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { finishOpening } from "./app/opening";
import { router } from "./app/router";
import { startWorker } from "./app/worker";
import { startSync } from "./data/outbox";
import { openCache, queryClient } from "./data/queries";

await openCache();
startSync();
startWorker();

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
void finishOpening();
