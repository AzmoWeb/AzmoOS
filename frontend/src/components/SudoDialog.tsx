// Déverrouillage du mode root : l'équivalent de « sudo -i » dans le navigateur.
import { useState } from "react";
import { ShieldAlert } from "lucide-react";
import { api } from "../api/client";
import { Modal } from "./overlay";
import { Button, Field, Input, PasswordInput } from "./ui";
import { t } from "../lib/i18n";

export interface RootStatus { active: boolean; until: number; totp: boolean; minutes: number }

export function SudoDialog({ user, totp, minutes, onClose, onUnlocked }: {
  user: string; totp: boolean; minutes: number; onClose: () => void; onUnlocked: (s: RootStatus) => void;
}) {
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setError("");
    try { onUnlocked(await api.post<RootStatus>("/api/files/root", { password, code })); }
    catch (err) { setError((err as Error).message); setPassword(""); }
    finally { setBusy(false); }
  };

  return (
    <Modal title={t("Accès root")} onClose={onClose}>
      <form onSubmit={submit}>
        <div className="sudo-term" aria-hidden>
          <div><span className="sudo-prompt">{user}@azmoos:~$</span> sudo -i</div>
          <div className="sudo-ask">[sudo] {t("mot de passe de")} {user} :</div>
        </div>
        <h3 className="sudo-title">{t("C'est comme « sudo -i » : entre ton mot de passe")}</h3>
        <p className="muted small" style={{ marginBottom: 14 }}>
          {t("Tu passes en super-utilisateur (root) pendant {0} minutes : tu peux ouvrir et modifier tous les fichiers du système (/etc, /home, /var, /opt…), pas seulement /DATA. Ce mode ne vaut que pour cet appareil, et chaque modification est notée dans le journal.", minutes)}
        </p>
        <div className="callout bad" style={{ marginBottom: 16 }}>
          <ShieldAlert />
          <div>{t("Une mauvaise modification peut empêcher le Pi de démarrer. Ne touche qu'aux fichiers que tu connais.")}</div>
        </div>
        <Field label={t("Mot de passe de {0}", user)}>
          <PasswordInput value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" autoFocus />
        </Field>
        {totp && (
          <Field label={t("Code de vérification")}>
            <Input value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" placeholder="123456" />
          </Field>
        )}
        {error && <div className="form-error">{error}</div>}
        <div className="row" style={{ justifyContent: "flex-end" }}>
          <Button type="button" variant="ghost" onClick={onClose}>{t("Annuler")}</Button>
          <Button type="submit" variant="primary" loading={busy} disabled={!password || (totp && code.length < 6)}>{t("Passer en root")}</Button>
        </div>
      </form>
    </Modal>
  );
}
