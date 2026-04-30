import { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import VerificationResult from "./VerificationResult";

const API_BASE_URL =
  (import.meta.env.VITE_API_URL || "http://localhost:8080") + "/api/v1";

export default function OnVerification() {
  const navigate = useNavigate();
  const [isSuccess, setIsSuccess] = useState(null);
  const [loading, setLoading] = useState(true);
  const [email, setEmail] = useState("");
  const [resending, setResending] = useState(false);
  const token = new URLSearchParams(globalThis.location.search).get("token");

  const verify = async () => {
    if (!token) {
      console.error("No token provided");
      setIsSuccess(false);
      setLoading(false);
      return;
    }

    console.log("Verifying token:", token);
    setLoading(true);

    try {
      const response = await fetch(`${API_BASE_URL}/verify`, {
        method: "POST",
        body: new URLSearchParams({ token }),
        headers: {
          "Content-Type": "application/x-www-form-urlencoded",
        },
      });

      if (response.ok) {
        console.log("Verification successful");
        setIsSuccess(true);
      } else {
        console.error("Verification failed");
        setIsSuccess(false);
      }
    } catch (error) {
      console.error("Error during verification:", error);
      setIsSuccess(false);
    } finally {
      setLoading(false);
    }
  };

  const handleResend = async () => {
    if (!email) {
      console.error("No email available");
      return;
    }

    setResending(true);

    try {
      const formData = new FormData();
      formData.append("email", email);

      const response = await fetch(`${API_BASE_URL}/resend`, {
        method: "POST",
        body: formData,
      });

      if (response.ok) {
        console.log("Resend successful");
        navigate("/auth/verification-sent", { state: { email } });
      } else {
        console.error("Resend failed");
      }
    } catch (error) {
      console.error("Error resending:", error);
    } finally {
      setResending(false);
    }
  };

  const handleChangeEmail = () => {
    navigate("/");
  };

  useEffect(() => {
    verify();
  }, [token]);

  if (loading) {
    return (
      <main id="center background">
        <div className="verify-card">
          <div style={{ textAlign: "center", padding: "40px" }}>
            <div
              className="spinner"
              style={{ margin: "0 auto", marginBottom: "16px" }}
            />
            <p>Verifying your email...</p>
          </div>
        </div>
      </main>
    );
  }

  return (
    <main id="center background">
      <VerificationResult
        isSuccess={isSuccess}
        email={email}
        setEmail={setEmail}
        onResend={handleResend}
        onChangeEmail={handleChangeEmail}
        resending={resending}
      />
    </main>
  );
}
