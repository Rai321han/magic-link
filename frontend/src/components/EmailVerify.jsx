import { useState } from "react";

export default function EmailVerify() {
  const [email, setEmail] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleSubmit = (e) => {
    e.preventDefault();

    setError("");

    if (!email.trim()) {
      setError("Email is required");
      return;
    }

    // simple email validation (optional but good)
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(email)) {
      setError("Please enter a valid email address");
      return;
    }

    setLoading(true);

    setTimeout(() => {
      setLoading(false);
    }, 1800);
  };

  return (
    <div className="verify-card">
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

      <h2 className="card-title">Please Use Certified Email</h2>
      <p className="card-desc">
        A certified email address guarantees secure and authenticated
        communication with a digital signature.
      </p>

      <form className="email-form" onSubmit={handleSubmit}>
        <input
          className={`input-field${error ? " error" : ""}`}
          type="email"
          required
          placeholder="Enter your email address"
          value={email}
          onChange={(e) => {
            setEmail(e.target.value);
          }}
          autoFocus
        />
        {error && <p className="input-error-msg">{error}</p>}

        <div className="btn-row">
          <button
            className="btn-primary"
            onClick={handleSubmit}
            disabled={loading}
          >
            {loading && <span className="spinner" />}
            {loading ? "Sending…" : "Verify Me"}
          </button>
        </div>
      </form>
    </div>
  );
}
