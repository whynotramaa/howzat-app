import { createRoot } from "react-dom/client";
import "../ui/tokens.css";
import "../ui/components.css";
import "../packs/packs.css";
import "./gallery.css";
import { App } from "./App";
createRoot(document.getElementById("root")!).render(<App />);
