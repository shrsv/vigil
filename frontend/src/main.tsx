import { createRoot } from "react-dom/client";
import App from "./App";
import "./index.css";

// Follow the system light/dark setting.
const dark = window.matchMedia("(prefers-color-scheme: dark)");
const apply = () => document.documentElement.classList.toggle("dark", dark.matches);
dark.addEventListener("change", apply);
apply();

createRoot(document.getElementById("root")!).render(<App />);
