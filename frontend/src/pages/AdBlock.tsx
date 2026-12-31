// Anti-pub : Pi-hole installé et piloté par Azmo OS, pour toute la maison.
import { useState } from "react";
import { ShieldBan, Play, Pause, CheckCircle2, AlertTriangle, Router, Smartphone, Youtube, ExternalLink, Download, EyeOff, Clock, House } from "lucide-react";
import { api } from "../api/client";
import { usePoll } from "../hooks/usePoll";
import { useUI } from "../components/overlay";
import { Badge, Button, Callout, Card, Field, Loading, PageHead, PasswordInput, Spinner, Switch, Tabs } from "../components/ui";
import { t, tServer } from "../lib/i18n";

interface Stats { total: number; blocked: number; percent: number; domains: number; clients: number; blocking: boolean; pausedFor: number }
interface Status { installed: boolean; running: boolean; managed: boolean; phase: string; message?: string; stats?: Stats; dnsWorks: boolean; internet: boolean; piIP: string; router?: string; adult: boolean; adultOffAt: number; adultBusy: boolean; home: boolean; leases: number }

const num = (n: number) => n.toLocaleString();

export function AdBlock() {
  const { toast } = useUI();
  const st = usePoll(() => api.get<Status>("/api/adblock"), 5000);
  const [busy, setBusy] = useState(false);
  const [pw, setPw] = useState("");
  const [choice, setChoice] = useState<string | null>(() => { try { return localStorage.getItem("azmo-adblock-box"); } catch { return null; } });
  if (!st.data) return <><PageHead title={t("Anti-pub")} /><Loading /></>;
  const d = st.data;
  const ip = d.piIP || location.hostname;
  const setting = d.phase === "installing" || d.phase === "configuring";

  const call = async (fn: () => Promise<unknown>, ok?: string) => {
    setBusy(true);
    try { await fn(); if (ok) toast(ok, "good"); st.reload(); } catch (e) { toast((e as Error).message, "bad"); } finally { setBusy(false); }
  };
  const pause = (s: number) => call(() => api.post("/api/adblock/pause", { seconds: s }), s ? t("Bloqueur en pause") : t("Bloqueur réactivé"));

  const guides: Record<string, { label: string; steps: string[] }> = {
    livebox: { label: t("Livebox (Orange)"), steps: [
      t("La Livebox ne permet pas de changer le serveur DNS donné aux appareils : règle-le sur chaque appareil (onglet « Appareil par appareil »)."),
      t("D'abord, fixe l'adresse du Pi : ouvre http://192.168.1.1 et connecte-toi (mot de passe par défaut : les premiers caractères de la clé Wi-Fi, sous la Livebox)."),
      t("Paramètres avancés → Réseau → DHCP → Baux DHCP statiques : choisis ton Raspberry Pi et attribue-lui {0}.", ip),
      t("Ensuite, sur chaque téléphone ou ordinateur à protéger, mets {0} comme DNS (étapes dans « Appareil par appareil »). Les noms des menus varient un peu selon la Livebox (4, 5, 6 ou 7).", ip),
    ] },
    freebox: { label: "Freebox", steps: [
      t("Ouvre mafreebox.freebox.fr et connecte-toi."),
      t("Paramètres de la Freebox → passe en mode avancé → DHCP."),
      t("Dans « Serveurs DNS », mets {0} en DNS 1 et efface les autres, puis enregistre.", ip),
      t("Dans « Baux statiques », réserve l'adresse {0} pour ton Pi : elle ne changera plus.", ip),
    ] },
    other: { label: t("Autre box"), steps: [
      t("Ouvre l'interface de ta box (souvent http://192.168.1.1 ou http://192.168.1.254)."),
      t("Cherche le réglage DHCP, puis « Serveurs DNS » ou « DNS primaire » : mets {0}.", ip),
      t("Réserve l'adresse {0} pour ton Pi (bail statique) pour qu'elle ne change pas.", ip),
      t("Si ta box ne permet pas de changer le DNS (fréquent chez SFR et Bouygues), règle-le sur chaque appareil : onglet « Appareil par appareil »."),
    ] },
    devices: { label: t("Appareil par appareil"), steps: [
      t("iPhone / iPad : Réglages → Wi-Fi → (i) à côté de ton réseau → Configurer le DNS → Manuel → supprime les serveurs et ajoute {0}.", ip),
      t("Android : Paramètres → Wi-Fi → ton réseau → Modifier → Options avancées → IP statique → DNS 1 : {0}.", ip),
      t("Windows : Paramètres → Réseau → Wi-Fi ou Ethernet → Attribution du serveur DNS → Modifier → Manuel → IPv4 → DNS préféré : {0}.", ip),
      t("Mac : Réglages Système → Réseau → Wi-Fi → Détails → DNS → + → {0}, et retire les autres.", ip),
    ] },
  };

  // Onglet ouvert : le choix de la personne, sinon la box détectée, sinon le cas général.
  const detected = d.router === "livebox" || d.router === "freebox" ? d.router : d.router ? "other" : null;
  const box = choice && guides[choice] ? choice : detected ?? "other";

  return (
    <>
      <PageHead title={t("Anti-pub")} sub={t("Bloque les pubs et les pisteurs sur tous les appareils de la maison (téléphones, ordinateurs, télé, consoles), sans rien installer dessus.")}
        actions={d.installed && d.running && d.managed && (
          <a className="btn" href={`http://${location.hostname}:8081/admin`} target="_blank" rel="noopener"><ExternalLink /> {t("Ouvrir Pi-hole")}</a>
        )} />

      {!d.installed ? (
        <Card title={t("Activer le bloqueur de pubs")} icon={<ShieldBan />}>
          <p className="muted" style={{ marginBottom: 14 }}>
            {t("Azmo OS installe Pi-hole avec des listes de blocage complètes (pubs, pisteurs, sites d'arnaque) et un mot de passe généré. Ensuite, tu règles ta box pour que toute la maison en profite.")}
          </p>
          <Button variant="primary" icon={<Download />} loading={busy} onClick={() => call(() => api.post("/api/adblock/enable"), t("Installation lancée"))}>{t("Activer le bloqueur")}</Button>
        </Card>
      ) : setting ? (
        <Card title={t("Installation en cours")} icon={<ShieldBan />}>
          <div className="row"><Spinner /> {d.phase === "installing" ? t("Téléchargement de Pi-hole (1 à 3 minutes)…") : t("Téléchargement des listes de blocage…")}</div>
        </Card>
      ) : !d.managed ? (
        <Card title={t("Relier Pi-hole à Azmo OS")} icon={<ShieldBan />}>
          <p className="muted" style={{ marginBottom: 12 }}>{t("Pi-hole est déjà installé. Entre son mot de passe d'administration pour voir les statistiques et le mettre en pause d'ici. Installé depuis l'App Store sans changement, c'est « azmoos ».")}</p>
          <Field label={t("Mot de passe Pi-hole")}><PasswordInput value={pw} onChange={(e) => setPw(e.target.value)} /></Field>
          <Button variant="primary" loading={busy} disabled={!pw} onClick={() => call(() => api.post("/api/adblock/adopt", { password: pw }), t("Pi-hole relié"))}>{t("Relier")}</Button>
        </Card>
      ) : (
        <>
          {d.phase === "error" && d.message && <Callout mood="bad" title={t("Un souci pendant l'installation")}>{tServer(d.message)}</Callout>}
          {!d.running && <Callout mood="warn" title={t("Pi-hole est arrêté")}>{t("Démarre-le depuis Mes applications. Tant qu'il est arrêté, les appareils réglés sur ton Pi n'ont plus internet : remets les DNS de ta box si tu le laisses arrêté.")}</Callout>}
          {d.stats && (
            <div className="grid grid-4" style={{ margin: "14px 0" }}>
              <Card flat><div className="tiny muted">{t("Requêtes aujourd'hui")}</div><b style={{ fontSize: 22 }}>{num(d.stats.total)}</b></Card>
              <Card flat><div className="tiny muted">{t("Bloquées")}</div><b style={{ fontSize: 22 }}>{num(d.stats.blocked)}</b> <span className="muted">({d.stats.percent.toFixed(1)} %)</span></Card>
              <Card flat><div className="tiny muted">{t("Appareils protégés")}</div><b style={{ fontSize: 22 }}>{d.stats.clients}</b></Card>
              <Card flat><div className="tiny muted">{t("Adresses bloquées")}</div><b style={{ fontSize: 22 }}>{num(d.stats.domains)}</b></Card>
            </div>
          )}
          <Card title={t("État du blocage")} icon={<ShieldBan />}
            right={d.stats && (d.stats.blocking ? <Badge mood="good" icon={<CheckCircle2 />}>{t("Actif")}</Badge> : <Badge mood="warn" icon={<Pause />}>{t("En pause")}</Badge>)}>
            <p className="small" style={{ marginBottom: 12 }}>
              {d.dnsWorks ? <><CheckCircle2 size={15} className="mood-good" style={{ verticalAlign: -3 }} /> {t("Le Pi bloque bien les adresses publicitaires.")}</>
                : !d.internet ? <><AlertTriangle size={15} className="mood-bad" style={{ verticalAlign: -3 }} /> {t("Pi-hole ne trouve aucun site : il n'arrive pas à joindre internet. Vérifie la connexion du Pi avant de régler ta box.")}</>
                : <><AlertTriangle size={15} className="mood-warn" style={{ verticalAlign: -3 }} /> {t("Le test de blocage ne passe pas encore : attends une minute après l'installation.")}</>}
              {d.stats && d.stats.clients <= 1 && <> {t("Aucun autre appareil ne l'utilise encore : règle ta box (ci-dessous).")}</>}
            </p>
            <div className="row">
              {d.stats?.blocking === false
                ? <Button icon={<Play />} loading={busy} onClick={() => pause(0)}>{t("Reprendre le blocage")}</Button>
                : <>
                  <Button icon={<Pause />} loading={busy} disabled={d.adult} onClick={() => pause(300)}>{t("Pause 5 min")}</Button>
                  <Button variant="ghost" loading={busy} disabled={d.adult} onClick={() => pause(1800)}>{t("30 min")}</Button>
                </>}
              <span className="small muted">{t("Un site ne marche plus ? Mets en pause, recharge le site, puis autorise-le dans Pi-hole.")}</span>
            </div>
          </Card>
          <Card title={t("Toute la maison, automatiquement")} icon={<House />}
            right={<Switch checked={d.home} disabled={busy} onChange={(v) => call(() => api.post("/api/adblock/home", { enabled: v }), v ? t("Mode toute la maison activé") : t("Mode toute la maison désactivé"))} label={t("Toute la maison, automatiquement")} />}>
            <p className="small muted" style={{ marginBottom: 8 }}>
              {t("Le Pi distribue lui aussi les adresses du réseau, plus vite que la box : les appareils qui se connectent reçoivent le Pi comme DNS et sont protégés sans rien régler. Rien à toucher sur la box.")}
            </p>
            {d.home && <p className="small"><CheckCircle2 size={15} className="mood-good" style={{ verticalAlign: -3 }} /> {t("{0} appareil(s) ont une adresse donnée par le Pi. Les autres y passent en se reconnectant au Wi-Fi.", d.leases)}</p>}
            <p className="small muted" style={{ marginTop: 8 }}>
              {t("Secours automatique : si le Pi s'éteint, la box continue de distribuer les adresses et chaque appareil revient vers elle tout seul en quelques minutes, sans coupure durable. Quelques appareils peuvent garder la configuration de la box : ils ne sont alors pas filtrés.")}
            </p>
          </Card>
          <Card title={t("Contenus pour adultes")} icon={<EyeOff />}
            right={<Switch checked={d.adult && !d.adultOffAt} disabled={busy || d.adultBusy}
              onChange={(v) => call(() => api.post("/api/adblock/adult", { enabled: v }), v ? t("Filtre activé") : t("Désactivation programmée dans 24 h"))} label={t("Contenus pour adultes")} />}>
            <p className="small muted" style={{ marginBottom: 10 }}>
              {t("Bloque les sites pornographiques, les sex-shops et les contenus explicites pour toute la connexion, force la recherche sécurisée sur Google, YouTube et Bing, et empêche les navigateurs de contourner le filtre.")}
            </p>
            {d.adultBusy && <div className="row small"><Spinner small /> {t("Application du filtre (une à deux minutes)…")}</div>}
            {d.adult && !d.adultOffAt && !d.adultBusy && (
              <p className="small"><CheckCircle2 size={15} className="mood-good" style={{ verticalAlign: -3 }} /> {t("Filtre actif. Pour t'aider à tenir, la pause du bloqueur est désactivée, et couper ce filtre ne prend effet qu'après 24 heures.")}</p>
            )}
            {d.adult && d.adultOffAt > 0 && (
              <div className="callout warn" style={{ marginTop: 6 }}>
                <Clock />
                <div style={{ flex: 1 }}>{t("Le filtre sera désactivé le {0}. Tu peux encore changer d'avis.", new Date(d.adultOffAt * 1000).toLocaleString())}</div>
                <Button size="sm" variant="primary" loading={busy} onClick={() => call(() => api.post("/api/adblock/adult", { enabled: true }), t("Le filtre reste actif"))}>{t("Garder le filtre")}</Button>
              </div>
            )}
            <p className="small muted" style={{ marginTop: 10 }}>
              {t("Ça protège les appareils qui utilisent le Pi comme DNS (avec une Livebox : ceux que tu as réglés un par un). Les données mobiles (4G/5G) et les VPN passent à côté : sur ton téléphone, active aussi Temps d'écran → Contenu et confidentialité → Contenu web → Limiter les sites pour adultes, avec un code que garde une personne de confiance.")}
            </p>
          </Card>
        </>
      )}

      <div className="grid grid-2" style={{ marginTop: 18 }}>
        <Card title={t("Brancher ta box")} icon={<Router />}>
          <p className="small muted" style={{ marginBottom: 12 }}>{t("Pour que toute la maison soit protégée, ta box doit donner l'adresse du Pi ({0}) comme serveur DNS.", ip)}</p>
          {detected && <p className="small" style={{ marginBottom: 10 }}><Badge mood="brand">{t("Box détectée : {0}", guides[detected]?.label ?? d.router ?? "")}</Badge></p>}
          <Tabs value={box} onChange={(v) => { setChoice(v); try { localStorage.setItem("azmo-adblock-box", v); } catch { /* stockage indisponible */ } }} tabs={Object.entries(guides).map(([id, g]) => ({ id, label: g.label, icon: id === "devices" ? <Smartphone /> : undefined }))} />
          <ol className="small" style={{ paddingLeft: 18, margin: 0, display: "grid", gap: 6, color: "var(--text-2)" }}>{guides[box].steps.map((s) => <li key={s}>{s}</li>)}</ol>
          <p className="small muted" style={{ marginTop: 12 }}>{t("Les appareils prennent le changement en se reconnectant au Wi-Fi (ou après un redémarrage). Si ton Pi s'éteint, ces appareils perdent internet : remets alors les DNS d'origine de ta box.")}</p>
        </Card>
        <Card title={t("Et YouTube ?")} icon={<Youtube />}>
          <p className="small" style={{ marginBottom: 10 }}>{t("Aucun bloqueur réseau ne peut retirer les pubs de YouTube : elles arrivent par les mêmes adresses que les vidéos. Pour YouTube, il faut un bloqueur dans l'appareil :")}</p>
          <ul className="small" style={{ paddingLeft: 18, margin: 0, display: "grid", gap: 6, color: "var(--text-2)" }}>
            <li>{t("Ordinateur : Firefox avec l'extension uBlock Origin.")}</li>
            <li>{t("iPhone, iPad, Android : le navigateur Brave, qui bloque aussi les pubs de YouTube sur le site.")}</li>
            <li>{t("Télé Android / Google TV : l'application SmartTube.")}</li>
          </ul>
        </Card>
      </div>
    </>
  );
}
