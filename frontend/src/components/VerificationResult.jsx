export default function VerificationResult({ isSuccess = false }) {
  return (
    <div className="verify-card">
      <div className={`status-icon-wrapper ${isSuccess ? "success" : "error"}`}>
        {isSuccess ? (
          <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
            <path
              d="M6 14.5l6 6 10-11"
              stroke="#16a34a"
              strokeWidth="2.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        ) : (
          <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
            <path
              d="M14 5v13M14 23v.5"
              stroke="#dc2626"
              strokeWidth="2.5"
              strokeLinecap="round"
            />
            <circle cx="14" cy="25" r="1.5" fill="#dc2626" />
          </svg>
        )}
      </div>

      <span className={`status-badge ${isSuccess ? "success" : "error"}`}>
        <svg width="10" height="10" viewBox="0 0 10 10" fill="currentColor">
          <circle cx="5" cy="5" r="5" />
        </svg>
        {isSuccess ? "Verified" : "Failed"}
      </span>

      <h2
        className={`card-title status-title ${isSuccess ? "success" : "error"}`}
      >
        {isSuccess ? "Email Verified Successfully!" : "Verification Failed"}
      </h2>
      <p className="card-desc">
        {isSuccess
          ? "Your email has been successfully verified. You can now access all features of your account."
          : "Unfortunately, we couldn't verify your email. Please try again or contact support if the issue persists."}
      </p>

      {isSuccess && (
        <div className="btn-row">
          <button
            className="btn-primary"
            onClick={() => (window.location.href = "/")}
          >
            Back to Home
          </button>
        </div>
      )}
    </div>
  );
}
