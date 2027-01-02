// Partage de connexion par USB : le Pi devient la carte réseau d'un ordinateur.
import { useState } from "react";
import { Usb, RotateCw, CheckCircle2, AlertTriangle, Zap, ShieldCheck } from "lucide-react";
import { api } from "../api/client";
import { usePoll } from "../hooks/usePoll";
import { useUI } from "../components/overlay";
import { Button, Card, Loading, Switch } from "../components/ui";
import { t } from "../lib/i18n";

interface UsbStatus { supported: boolean; enabled: boolean; rebootNeeded: boolean; active: boolean; connected: boolean; filtered: boolean; powerLow: boolean; family: string }

export function UsbShareCard() {
  const { toast, confirm } = useUI();
  const st = usePoll(() => api.get<UsbStatus>("/api/network/usb"), 5000);
  const [busy, setBusy] = useState(false);
  if (!st.data) return <Card title={t("Partage de connexion par USB")} icon={<Usb />}><Loading /></Card>;
  const d = st.data;
  const port = d.family === "pizero2" ? t("le port micro-USB marqué « USB » (celui du milieu, pas « PWR »)") : t("le port USB-C du Pi, celui qui sert d'habitude à l'alimenter (pas les ports USB bleus ou noirs)");

  const set = async (v: boolean) => {
    setBusy(true);
    try { st.setData(await api.put<UsbStatus>("/api/network/usb", { enabled: v })); toast(v ? t("Partage USB activé") : t("Partage USB désactivé"), "good"); }
    catch (e) { toast((e as Error).message, "bad"); } finally { setBusy(false); }
  };
  const reboot = async () => {
    if (!(await confirm({ title: t("Redémarrer ton Pi ?"), confirm: t("Redémarrer"), body: t("Ton Pi sera de retour dans environ une minute. Cette page se reconnectera toute seule.") }))) return;
    try { await api.post("/api/system/power", { action: "reboot" }); toast(t("Déconnecté")); } catch (e) { toast((e as Error).message, "bad"); }
  };

  return (
    <Card title={t("Partage de connexion par USB")} icon={<Usb />}
      right={d.supported && <Switch checked={d.enabled} disabled={busy} onChange={set} label={t("Partage de connexion par USB")} />}>
      <p className="small muted" style={{ marginBottom: 10 }}>
        {t("Branche un ordinateur sur le Pi avec un câble USB : le Pi devient sa carte réseau et lui partage sa connexion internet. Windows, Mac et Linux le reconnaissent sans pilote.")}
      </p>
      {!d.supported ? (
        <p className="small"><AlertTriangle size={15} className="mood-warn" style={{ verticalAlign: -3 }} /> {t("Ce modèle ne sait pas faire carte réseau USB (Pi 4, Pi 5 ou Zero 2 nécessaire). Utilise plutôt un câble Ethernet.")}</p>
      ) : !d.enabled ? null : d.rebootNeeded ? (
        <div className="callout" style={{ marginBottom: 10 }}>
          <RotateCw />
          <div style={{ flex: 1 }}>{t("Redémarre le Pi pour que son port USB change de rôle. Ensuite, branche le câble comme indiqué ci-dessous.")}</div>
          <Button size="sm" onClick={reboot}>{t("Redémarrer")}</Button>
        </div>
      ) : d.connected ? (
        <p className="small"><CheckCircle2 size={15} className="mood-good" style={{ verticalAlign: -3 }} /> {t("Ordinateur branché : il utilise la connexion du Pi.")}
          {d.filtered && <> <ShieldCheck size={15} className="mood-good" style={{ verticalAlign: -3 }} /> {t("Il passe aussi par le bloqueur de pubs.")}</>}</p>
      ) : (
        <p className="small"><AlertTriangle size={15} className="mood-warn" style={{ verticalAlign: -3 }} /> {t("Prêt. Aucun ordinateur détecté : vérifie le port utilisé sur le Pi.")}</p>
      )}
      {d.enabled && d.powerLow && (
        <div className="callout warn" style={{ margin: "10px 0" }}>
          <Zap />
          <div>{t("Alimentation trop faible : le port de l'ordinateur ne donne pas assez de courant au Pi. Utilise un port USB-C du PC (de préférence à l'arrière, sur la carte mère) et évite de brancher des disques sur le Pi.")}</div>
        </div>
      )}
      {d.supported && (
        <ol className="small" style={{ paddingLeft: 18, margin: "8px 0 0", display: "grid", gap: 6, color: "var(--text-2)" }}>
          <li>{t("Active le partage, puis redémarre le Pi.")}</li>
          <li>{t("Débranche le chargeur du Pi, et branche le câble entre l'ordinateur et {0}. C'est l'ordinateur qui alimente le Pi.", port)}</li>
          <li>{t("Une nouvelle carte réseau apparaît sur l'ordinateur au bout d'une trentaine de secondes.")}</li>
        </ol>
      )}
      {d.supported && (
        <p className="small muted" style={{ marginTop: 10 }}>
          {t("Si l'ordinateur s'éteint ou se met en veille, le Pi s'éteint aussi (et avec lui le bloqueur de pubs pour le reste de la maison). Pour un Pi branché en permanence, un câble Ethernet entre le Pi et le PC est plus fiable.")}
        </p>
      )}
    </Card>
  );
}
