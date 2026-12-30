import { Box, Button, Link as MuiLink, Typography } from "@mui/material";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { type ReactNode, useEffect, useRef } from "react";
import { Link, useLocation } from "react-router";
import { useAccount } from "../account";
import { historic, prehistoric } from "../periods";
import { siteName } from "../site";
import { Logo } from "./Logo";
import { Sender } from "./Vestigia";

const columns = { display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "220px minmax(0, 640px)" }, columnGap: 5 } as const;

/** En side for sig selv, der fylder hele vinduet. Guiden bliver liggende bagved. */
export function Page({ title, back = "Tilbage til kortet", onBack, children }: { title: string; back?: string; onBack: () => void; children: ReactNode }) {
  const { search, pathname } = useLocation();
  const account = useAccount();
  const main = useRef<HTMLElement>(null);
  useEffect(() => {
    const before = document.title;
    document.title = `${title} – ${siteName}`;
    return () => { document.title = before; };
  }, [title]);
  // Så skærmlæsere begynder på siden, og piletasterne ruller den.
  useEffect(() => main.current?.focus(), []);
  const link = (to: string, text: string) => (
    <MuiLink component={Link} to={{ pathname: to, search }} aria-current={pathname === to ? "page" : undefined} underline={pathname === to ? "none" : "always"} variant="body2" sx={{ p: 1, "&[aria-current]": { color: "text.primary", fontWeight: 600 } }}>{text}</MuiLink>
  );
  return (
    <Box sx={{ position: "fixed", inset: 0, zIndex: 40, display: "flex", bgcolor: "background.paper" }}>
      {/* De samme jordlag som i guiden. */}
      <Box aria-hidden sx={{ display: { xs: "none", md: "flex" }, flexDirection: "column", width: 20, flexShrink: 0 }}>
        {[...historic, ...prehistoric].map((p) => <Box key={p.name} sx={{ flex: 1, bgcolor: p.color }} />)}
      </Box>
      <Box sx={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column" }}>
        <Box component="header" sx={{ display: "flex", alignItems: "center", pl: { xs: 2.5, md: 4 }, pr: { xs: 1.5, md: 3 }, pt: "calc(10px + env(safe-area-inset-top))", pb: 1 }}>
          <Box sx={{ mr: "auto" }}>
            <Typography variant="h1" component="div" sx={{ fontSize: 25, whiteSpace: "nowrap" }}>
              <MuiLink component={Link} to="/" underline="none" color="inherit" sx={{ display: "flex", alignItems: "center", gap: 1 }}><Logo />{siteName}</MuiLink>
            </Typography>
            <Sender />
          </Box>
          {account.enabled && link("/konto", account.data === null ? "Log ind" : "Konto")}
          {link("/om", "Om")}
        </Box>
        <Box component="main" ref={main} tabIndex={-1} sx={{ flex: 1, minHeight: 0, overflowY: "auto", "&:focus-visible": { outline: "none" } }}>
          <Box component="article" sx={{ width: "fit-content", maxWidth: "100%", mx: "auto", px: { xs: 2.5, md: 4 }, pt: { xs: 0.5, md: 5 }, pb: "calc(64px + env(safe-area-inset-bottom))" }}>
            <Box sx={{ ...columns, alignItems: "center" }}>
              <Button onClick={onBack} startIcon={<ArrowLeftIcon size={18} aria-hidden />} sx={{ justifySelf: "start", ml: -1 }}>{back}</Button>
              <Typography variant="h1" sx={{ fontSize: { md: "3rem" }, mt: { xs: 1, md: 0 } }}>{title}</Typography>
            </Box>
            {children}
          </Box>
        </Box>
      </Box>
    </Box>
  );
}

/** Et afsnit med overskriften i margenen, når der er plads. */
export function Section({ title, children }: { title?: string; children: ReactNode }) {
  return (
    <Box sx={{ ...columns, rowGap: 0.5, mt: title ? { xs: 3, md: 5 } : { xs: 1.5, md: 2 } }}>
      {title && <Typography variant="h2">{title}</Typography>}
      <Box sx={{ gridColumn: { md: 2 }, "&& > * + *": { mt: 1.5 } }}>{children}</Box>
    </Box>
  );
}
