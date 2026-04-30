import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Route, Routes } from "react-router";
import "./index.css";
import App from "./App.jsx";
import VerificationSent from "./components/VerificationSent.jsx";
import OnVerification from "./components/OnVerification.jsx";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route index element={<App />} />
        <Route path="/auth/verification-sent" element={<VerificationSent />} />
        <Route path="/auth/verify" element={<OnVerification />} />
      </Routes>
    </BrowserRouter>
  </StrictMode>
);
