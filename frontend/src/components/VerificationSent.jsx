import { useState } from "react";
import { useLocation, useNavigate } from "react-router";

const API_BASE_URL =
  (import.meta.env.VITE_API_URL || "http://localhost:8080") + "/api/v1";

export default function VerificationSent() {
  const location = useLocation();
  const navigate = useNavigate();
  const email = location.state?.email || "";
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  const handleResend = async () => {
    setLoading(true);
    setMessage("");
    setError("");

    try {
      const formData = new FormData();
      formData.append("email", email);

      const response = await fetch(`${API_BASE_URL}/resend`, {
        method: "POST",
        body: formData,
      });

      if (response.ok) {
        setMessage("Verification email resent! Check your inbox.");
      } else {
        setError("Failed to resend email. Please try again.");
      }
    } catch (err) {
      console.error("Resend error:", err);
      setError("Error resending email");
    } finally {
      setLoading(false);
    }
  };

  const handleChangeEmail = () => {
    navigate("/");
  };

  return (
    <main id="center background">
      <div className="verify-card">
        {/* Envelope icon — same as EmailVerify but with a send arc animation */}
        <div className="email-icon-wrapper">
          <div className="envelope">
            <svg width="22" height="18" viewBox="0 0 22 18" fill="none">
              <path
                d="M1 1h20v16H1V1z"
                fill="#fff"
                opacity=".2"
                stroke="#fff"
                strokeWidth="1.4"
              />
              <path
                d="M1 1l10 9L21 1"
                stroke="#fff"
                strokeWidth="1.6"
                strokeLinecap="round"
              />
            </svg>
          </div>
          <span className="paper-plane">✈️</span>
        </div>

        <span className="status-badge sent">
          <svg width="10" height="10" viewBox="0 0 10 10" fill="currentColor">
            <circle cx="5" cy="5" r="5" />
          </svg>
          Email Sent
        </span>

        <h2 className="card-title">Check Your Inbox</h2>
        <p className="card-desc">
          We've sent a verification link to the address below. Click the link in
          the email to certify your account — it expires
          in&nbsp;15&nbsp;minutes.
        </p>

        {email && <div className="status-detail">{email}</div>}

        {message && (
          <div
            style={{
              fontSize: "13px",
              color: "#16a34a",
              background: "#f0fdf4",
              border: "1px solid #bbf7d0",
              borderRadius: "6px",
              padding: "8px 12px",
              marginBottom: "16px",
            }}
          >
            {message}
          </div>
        )}

        {error && (
          <div
            style={{
              fontSize: "13px",
              color: "#dc2626",
              background: "#fef2f2",
              border: "1px solid #fecaca",
              borderRadius: "6px",
              padding: "8px 12px",
              marginBottom: "16px",
            }}
          >
            {error}
          </div>
        )}

        <div className="btn-row">
          <button
            className="btn-primary"
            onClick={handleResend}
            disabled={loading}
          >
            {loading && <span className="spinner" />}
            {loading ? "Resending…" : "Resend Email"}
          </button>
          <button className="btn-secondary" onClick={handleChangeEmail}>
            Change Email
          </button>
        </div>
      </div>
    </main>
  );
}
