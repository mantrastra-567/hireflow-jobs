import { useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import api, { uploadImage } from "../api";

export default function RegisterPage() {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [avatarFile, setAvatarFile] = useState(null);
  const [avatarError, setAvatarError] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const fileInputRef = useRef(null);
  const navigate = useNavigate();

  const submitRegistration = async (avatarUrl = "") => {
    try {
      await api.post("/auth/register", { name, email, password, avatarUrl });
      navigate("/login");
    } catch (err) {
      setError(err.response?.data?.error || "Registration failed");
    }
  };

  const handleAvatarChange = (e) => {
    const file = e.target.files?.[0] || null;
    setAvatarFile(file);
    setAvatarError("");
  };

  const clearAvatarSelection = () => {
    setAvatarFile(null);
    setAvatarError("");
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  };

  const handleContinueWithoutAvatar = async () => {
    clearAvatarSelection();
    setError("");
    setSubmitting(true);
    try {
      await submitRegistration("");
    } finally {
      setSubmitting(false);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setAvatarError("");
    setSubmitting(true);
    try {
      let avatarUrl = "";
      if (avatarFile) {
        try {
          avatarUrl = await uploadImage(avatarFile);
        } catch (uploadErr) {
          const reason =
            uploadErr.code === "ECONNABORTED"
              ? "Avatar upload timed out."
              : uploadErr.response?.data?.error || "Avatar upload failed.";
          setAvatarError(
            `${reason} Your form details are preserved—retry uploading or continue without an avatar.`
          );
          return;
        }
      }
      await submitRegistration(avatarUrl);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14">
      <div className="rounded-md border border-zinc-800 bg-zinc-900/60 p-6 space-y-5">
        <h1 className="text-2xl font-bold text-white">Create Account</h1>
        {error && <div className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-300">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <input placeholder="Full Name" value={name} onChange={(e) => setName(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="email" placeholder="Email" value={email} onChange={(e) => setEmail(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <input type="password" placeholder="Strong password (8+ chars, A-Z, a-z, 0-9, symbol)" value={password} onChange={(e) => setPassword(e.target.value)} required className="w-full rounded-sm border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-white" />
          <div className="space-y-2">
            <label className="block text-xs text-zinc-400">Profile Avatar (Optional)</label>
            <div className="flex items-center gap-2">
              <input ref={fileInputRef} type="file" accept="image/*" onChange={handleAvatarChange} className="text-xs text-zinc-400" />
              {avatarFile && (
                <button type="button" onClick={clearAvatarSelection} className="text-xs text-zinc-400 underline hover:text-white">
                  Remove
                </button>
              )}
            </div>
            {avatarError && (
              <div className="rounded-sm border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-200 space-y-2">
                <p>{avatarError}</p>
                <div className="flex flex-wrap gap-2">
                  <button
                    type="submit"
                    disabled={submitting}
                    className="rounded-sm border border-amber-400/40 bg-amber-500/20 px-2.5 py-1 font-medium text-amber-100 hover:bg-amber-500/30 disabled:opacity-50"
                  >
                    Retry Avatar Upload
                  </button>
                  <button
                    type="button"
                    onClick={handleContinueWithoutAvatar}
                    disabled={submitting}
                    className="rounded-sm border border-zinc-600 bg-zinc-800 px-2.5 py-1 font-medium text-zinc-100 hover:bg-zinc-700 disabled:opacity-50"
                  >
                    Continue Without Avatar
                  </button>
                </div>
              </div>
            )}
          </div>
          <button type="submit" disabled={submitting} className="w-full rounded-sm py-2.5 text-sm font-semibold text-white disabled:opacity-50" style={{ backgroundColor: "#059669" }}>
            {submitting ? "Creating account..." : "Register"}
          </button>
        </form>
        <p className="text-center text-xs text-zinc-400">Already registered? <Link to="/login" className="underline text-white">Sign In</Link></p>
      </div>
    </div>
  );
}