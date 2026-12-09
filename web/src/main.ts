import { createApp } from "vue";
import App from "./App.vue";
import { applyDisplay, storedDisplay } from "./display";
import "./styles.css";

// Projection mode, as this browser last chose it, before the app first
// draws (no inline script: the Content-Security-Policy allows only the
// page's own scripts).
applyDisplay(storedDisplay());

createApp(App).mount("#app");
