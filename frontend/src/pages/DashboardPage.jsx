import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { ExternalLink, Loader2, XCircle } from "lucide-react";
import api from "../api";

const STAGES = ["pending", "interview", "offer", "hired"];

export default function DashboardPage({ user }) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [msg, setMsg] = useState("");

  const load = () => {
    if (!user) { setLoading(false); return; }
    setLoading(true);
    api.get("/applications/my").then((r) => setRecords(r.data?.data || [])).catch(() => setRecords([])).finally(() => setLoading(false));
  };
  useEffect(() => { load(); }, [user]);

  const handleWithdraw = async (id) => {
    try {
      await api.put(`/applications/${id}/cancel`);
      setMsg("Application withdrawn.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Could not withdraw");
    }
  };

  if (!user) return (
    <div className="mx-auto max-w-3xl px-4 py-16 text-center space-y-4">
      <h1 className="text-2xl font-bold text-white">Sign in to track your Applications</h1>
      <Link to="/login" className="inline-block rounded-sm px-5 py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#059669" }}>Go to Sign In</Link>
    </div>
  );

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div><h1 className="text-2xl font-bold text-white">Candidate Pipeline &amp; Applications</h1><p className="text-sm text-zinc-400">{user.name} · {user.userCode}</p></div>
        <Link to="/" className="text-sm underline text-zinc-300">Browse Open Roles</Link>
      </div>
      {msg && <div className="rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-300">{msg}</div>}
      {loading ? <div className="py-12 text-center"><Loader2 className="mx-auto h-6 w-6 animate-spin" /></div> : records.length === 0 ? (
        <div className="rounded-md border border-zinc-800 bg-zinc-900/40 p-10 text-center text-zinc-400">No applications submitted yet.</div>
      ) : (
        <div className="space-y-4">
          {records.map((rec) => {
            const stageIdx = STAGES.indexOf(rec.status === "confirmed" ? "pending" : rec.status);
            return (
              <div key={rec._id} className="rounded-md border border-zinc-800 bg-zinc-900/60 p-5 space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <span className="font-mono text-xs text-emerald-400">{rec.referenceCode}</span>
                    <h3 className="text-base font-semibold text-white">{rec.targetTitle}</h3>
                    {rec.resumeUrl && <a href={rec.resumeUrl} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 text-xs text-zinc-400 hover:text-white mt-0.5"><ExternalLink className="h-3 w-3" /> Portfolio / Resume</a>}
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="rounded-sm bg-zinc-800 px-2.5 py-1 text-xs font-medium capitalize text-zinc-200">{rec.status}</span>
                    {rec.status !== "cancelled" && rec.status !== "hired" && (
                      <button type="button" onClick={() => handleWithdraw(rec._id)} className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300"><XCircle className="h-3.5 w-3.5" /> Withdraw</button>
                    )}
                  </div>
                </div>
                <div className="grid grid-cols-4 gap-2 border-t border-zinc-800 pt-3">
                  {STAGES.map((st, idx) => (
                    <div key={st} className={`rounded-sm px-2 py-1 text-center text-[11px] font-medium capitalize border ${rec.status === "cancelled" ? "border-zinc-800 text-zinc-600" : idx <= stageIdx ? "border-emerald-500/40 bg-emerald-500/15 text-emerald-300" : "border-zinc-800 text-zinc-500"}`}>
                      {st}
                    </div>
                  ))}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
