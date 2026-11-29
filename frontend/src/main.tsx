import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "@fontsource-variable/plus-jakarta-sans";
import "./styles/global.css";
import { App } from "./App";
import { UIProvider } from "./components/overlay";
import { ErrorBoundary } from "./components/ErrorBoundary";

try {
  const t = localStorage.getItem("azmo-theme");
  if (t) document.documentElement.dataset.theme = t;
} catch { /* stockage indisponible */ }

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <UIProvider>
      <ErrorBoundary><App /></ErrorBoundary>
    </UIProvider>
  </StrictMode>,
);
