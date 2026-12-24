// Mode silencieux : ventilateur doux, disques en veille, tâches de fond discrètes.
import { useState } from "react";
import { VolumeX, Fan, HardDrive, Gauge, RotateCw, Thermometer, ShieldAlert, ShieldCheck } from "lucide-react";
import { api } from "../api/client";
import { usePoll } from "../hooks/usePoll";
import { useUI } from "../components/overlay";
import { Badge, Button, Card, Loading, Switch, ToggleRow } from "../components/ui";
import { t } from "../lib/i18n";

interface QuietSettings { enabled: boolean; fan: boolean; disks: boolean; diskIdle: number; background: boolean }
interface QuietStatus {
  settings: QuietSettings;
  fan: "managed" | "unmanaged" | "none" | "off";
  fanLevel: number;
  disks: string[];
  diskTool: boolean;
  governor: string;
  background: boolean;
  rebootNeeded: boolean;
  tempC: number;
  hot: boolean;
}

export function QuietCard() {
  const { toast, confirm } = useUI();
  const st = usePoll(() => api.get<QuietStatus>("/api/quiet"), 15000);
  const [busy, setBusy] = useState(false);
  if (!st.data) return <Card title={t("Mode silencieux")} icon={<VolumeX />}><Loading /></Card>;
  const d = st.data;
  const q = d.settings;

  const save = async (next: QuietSettings) => {
    setBusy(true);
    try { st.setData(await api.put<QuietStatus>("/api/quiet", next)); }
    catch (e) { toast((e as Error).message, "bad"); }
    finally { setBusy(false); }
  };
  const set = <K extends keyof QuietSettings>(k: K, v: QuietSettings[K]) => save({ ...q, [k]: v });
  const reboot = async () => {
    if (!(await confirm({ title: t("Redémarrer ton Pi ?"), confirm: t("Redémarrer"), body: t("Ton Pi sera de retour dans environ une minute. Cette page se reconnectera toute seule.") }))) return;
    try { await api.post("/api/system/power", { action: "reboot" }); toast(t("Déconnecté")); } catch (e) { toast((e as Error).message, "bad"); }
  };

  const fanText = !q.enabled || !q.fan ? t("Réglage d'origine")
    : d.fan === "managed" ? t("Coupé tant que le Pi est frais (moins de 60 °C), puis à fond dès 75 °C comme d'origine : aucun risque de surchauffe.")
    : d.fan === "unmanaged" ? t("Aucun ventilateur pilotable. S'il tourne tout le temps, il est branché en direct sur le 5 V : branche-le sur la broche GPIO 14 (ventilateur officiel) pour qu'il s'arrête au repos.")
    : t("Pas de réglage possible sur cette machine");

  return (
    <Card title={t("Mode silencieux")} icon={<VolumeX />}
      right={<Switch checked={q.enabled} disabled={busy} onChange={(v) => set("enabled", v)} label={t("Mode silencieux")} />}>
      <p className="muted small" style={{ marginBottom: 6 }}>
        {t("Ton Pi reste discret et réactif : moins de bruit de ventilateur et de disque, et les mises à jour ou sauvegardes ne ralentissent pas l'interface. Tout est réversible.")}
      </p>
      {d.hot && (
        <div className="callout bad" style={{ margin: "10px 0" }}>
          <ShieldAlert />
          <div>{t("Protection contre la surchauffe active ({0} °C) : ventilateur à fond, mises à jour et sauvegardes programmées en attente jusqu'à ce que le Pi redescende sous 70 °C.", d.tempC.toFixed(0))}</div>
        </div>
      )}
      {d.rebootNeeded && (
        <div className="callout" style={{ margin: "10px 0" }}>
          <RotateCw />
          <div style={{ flex: 1 }}>{t("Le nouveau réglage du ventilateur s'appliquera au prochain redémarrage.")}</div>
          <Button size="sm" onClick={reboot}>{t("Redémarrer")}</Button>
        </div>
      )}
      <div style={{ opacity: q.enabled ? 1 : 0.5 }}>
        <ToggleRow title={<span className="row" style={{ gap: 8 }}><Fan size={16} /> {t("Ventilateur silencieux")}</span>}
          desc={fanText} checked={q.fan} disabled={!q.enabled || busy} onChange={(v) => set("fan", v)} />
        <ToggleRow title={<span className="row" style={{ gap: 8 }}><HardDrive size={16} /> {t("Disques durs en veille")}</span>}
          desc={!d.diskTool ? t("Outil hdparm absent : relance la commande d'installation pour l'ajouter.")
            : d.disks.length ? t("En veille après {0} min sans activité : {1}. Le premier accès après la veille prend quelques secondes.", q.diskIdle, d.disks.join(", "))
            : t("Les disques durs USB s'arrêtent après {0} min sans activité (les SSD et cartes SD ne font pas de bruit).", q.diskIdle)}
          checked={q.disks} disabled={!q.enabled || busy} onChange={(v) => set("disks", v)} />
        {q.enabled && q.disks && (
          <div className="row small" style={{ margin: "-4px 0 8px 24px" }}>
            <span className="muted">{t("Mise en veille après")}</span>
            <select className="select" style={{ width: "auto", height: 30 }} value={q.diskIdle} disabled={busy} onChange={(e) => set("diskIdle", +e.target.value)}>
              {[10, 20, 30, 60, 120].map((m) => <option key={m} value={m}>{t("{0} min", m)}</option>)}
            </select>
          </div>
        )}
        <ToggleRow title={<span className="row" style={{ gap: 8 }}><Gauge size={16} /> {t("Tâches de fond discrètes")}</span>}
          desc={t("Mises à jour, sauvegardes et installations passent après le reste : l'interface et tes applications restent fluides.")}
          checked={q.background} disabled={!q.enabled || busy} onChange={(v) => set("background", v)} />
      </div>
      <p className="small muted" style={{ marginTop: 12 }}>
        <ShieldCheck size={14} style={{ verticalAlign: -2, marginRight: 6, color: "var(--good)" }} />
        {t("Protection contre la surchauffe toujours active, même mode silencieux coupé : au-delà de 78 °C pendant une minute (ou 83 °C d'un coup), le ventilateur passe à fond, les tâches lourdes attendent, et tu es prévenu.")}
      </p>
      <div className="row small muted" style={{ marginTop: 10, gap: 14 }}>
        {d.tempC > 0 && <span className="row" style={{ gap: 4 }}><Thermometer size={14} /> {d.tempC.toFixed(0)} °C</span>}
        {d.fanLevel >= 0 && <span className="row" style={{ gap: 4 }}><Fan size={14} /> {t("Ventilateur à {0} %", d.fanLevel)}</span>}
        {d.governor && <Badge>{t("Processeur : {0}", d.governor)}</Badge>}
      </div>
    </Card>
  );
}

