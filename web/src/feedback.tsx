import { useEffect, useState } from "react";
import { X } from "lucide-react";

type Message = { role: "status" | "alert"; text: string };

export function useFeedback(initial = "") {
  const [message, setMessage] = useState<Message | null>(
    initial ? { role: "status", text: initial } : null,
  );

  function clear() {
    setMessage(null);
  }
  function setError(text: string) {
    setMessage({ role: "alert", text });
  }
  function setNotice(text: string) {
    setMessage({ role: "status", text });
  }
  function clearNotice() {
    setMessage((current) => (current?.role === "status" ? null : current));
  }

  useEffect(() => {
    if (message?.role !== "status") return;
    const timer = window.setTimeout(clear, 5000);
    return () => window.clearTimeout(timer);
  }, [message]);

  const feedback = message && (
    <div className="toast">
      <span role={message.role}>{message.text}</span>
      <button type="button" aria-label="Dismiss notification" onClick={clear}>
        <X />
      </button>
    </div>
  );
  return { feedback, clear, clearNotice, setError, setNotice };
}
