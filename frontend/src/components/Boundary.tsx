import { Component, type ReactNode } from "react";
import { Box } from "@mui/material";
import { Notice } from "./ResultList";

type Props = { children: ReactNode; message: string; onError?: () => void };

/**
 * Viser en besked, når noget indeni fejler. Uden den fjerner React hele siden.
 * Siden hentes forfra, for browseren kan huske, at en fil ikke kunne hentes, og
 * efter en udrulning findes den gamle fil ikke længere.
 */
export class Boundary extends Component<Props, { failed: boolean }> {
  override state = { failed: false };
  static getDerivedStateFromError() { return { failed: true }; }
  override componentDidCatch() { this.props.onError?.(); }
  override render() {
    if (!this.state.failed) return this.props.children;
    return (
      <Box role="alert" sx={{ height: "100%", display: "grid", placeContent: "center", bgcolor: "background.paper", color: "text.primary" }}>
        <Notice action="Hent siden igen" onAction={() => window.location.reload()}>{this.props.message}</Notice>
      </Box>
    );
  }
}
