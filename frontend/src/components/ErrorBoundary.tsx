// Filet de sécurité : si une page plante, on affiche l'erreur au lieu d'un écran noir.
import { Component, type ReactNode } from "react";
import { t } from "../lib/i18n";

type Props = { children: ReactNode; resetKey?: string };
type State = { error: Error | null };

export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };
  static getDerivedStateFromError(error: Error): State { return { error }; }
  componentDidUpdate(prev: Props) {
    if (prev.resetKey !== this.props.resetKey && this.state.error) this.setState({ error: null });
  }
  render() {
    if (!this.state.error) return this.props.children;
    return (
      <div className="crash" role="alert">
        <h2>{t("Cette page n'a pas pu s'afficher")}</h2>
        <p>{t("Le reste d'Azmo OS fonctionne. Recharge la page ; si le problème revient, copie le message ci-dessous dans un rapport de bug.")}</p>
        <pre>{this.state.error.message}</pre>
        <button className="btn primary" onClick={() => window.location.reload()}>{t("Recharger")}</button>
      </div>
    );
  }
}
