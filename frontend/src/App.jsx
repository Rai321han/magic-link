import "./App.css";
import { useState } from "react";
import { useNavigate } from "react-router";
import EmailVerify from "./components/EmailVerify";

const API_BASE_URL =
  (import.meta.env.VITE_API_URL || "http://localhost:8080") + "/api/v1";

function App() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");

  const verifyEmail = async (emailInput) => {
    console.log("Submitting email for verification:", emailInput);
    setError("");
    setEmail(emailInput);

    const formData = new FormData();
    formData.append("email", emailInput);

    try {
      const response = await fetch(`${API_BASE_URL}/send`, {
        method: "POST",
        body: formData,
      });

      if (response.ok) {
        // Navigate to verification sent page
        navigate("/auth/verification-sent", { state: { email: emailInput } });
      } else {
        setError("Failed to send verification email");
      }
    } catch (err) {
      console.error("Error:", err);
      setError("Error sending verification email");
    }
  };

  return (
    <main id="center background">
      <EmailVerify onVerify={verifyEmail} error={error} />
    </main>
  );
}

export default App;
