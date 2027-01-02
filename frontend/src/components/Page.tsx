import { Box, Button, Link as MuiLink, Typography, useMediaQuery, useTheme } from "@mui/material";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { type ReactNode, useEffect, useRef } from "react";
import { Link } from "react-router";
import { historic, prehistoric } from "../periods";
import { siteName } from "../site";
import { GuideMenu } from "./GuideMenu";
import { Logo } from "./Logo";
import { MapLinks } from "./MapLinks";
import { Sender } from "./Vestigia";

const columns = { display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "220px minmax(0, 640px)" }, columnGap: 5 } as const;

/** En side for sig selv, der fylder hele vinduet. Guiden bliver liggende bagved. */
export function Page({ title, tab = title, back = "Tilbage til kortet", onBack, children }: { title: string; tab?: string; back?: string; onBack: () => void; children: ReactNode }) {
  const main = useRef<HTMLElement>(null);
  const desktop = useMediaQuery(useTheme().breakpoints.up("md"));
  useEffect(() => {
    const before = document.title;
    document.title = `${tab} – ${siteName}`;
    return () => { document.title = before; };
  }, [tab]);
  // Så skærmlæsere begynder på siden, og piletasterne ruller den.
  useEffect(() => main.current?.focus(), []);
  return (
    <Box sx={{ position: "fixed", inset: 0, zIndex: 40, display: "flex", pl: "env(safe-area-inset-left)", pr: "env(safe-area-inset-right)", bgcolor: "background.paper" }}>
      {/* De samme jordlag som i guiden. */}
      <Box aria-hidden sx={{ display: { xs: "none", md: "flex" }, flexDirection: "column", width: 20, flexShrink: 0 }}>
        {[...historic, ...prehistoric].map((p) => <Box key={p.name} sx={{ flex: 1, bgcolor: p.color }} />)}
      </Box>
      <Box sx={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column" }}>
        <Box component="header" sx={{ display: "flex", alignItems: "center", gap: 1, pl: { xs: 2.5, md: 4 }, pr: { xs: 1.5, md: 3 }, pt: "calc(10px + env(safe-area-inset-top))", pb: 1 }}>
          <Typography variant="h1" component="div" sx={{ fontSize: 25, whiteSpace: "nowrap", mr: "auto" }}>
            <MuiLink component={Link} to="/" underline="none" color="inherit" sx={{ display: "flex", alignItems: "center", gap: 1 }}><Logo size={32} />{siteName}</MuiLink>
          </Typography>
          {desktop ? <MapLinks /> : <GuideMenu />}
        </Box>
        <Box component="main" ref={main} tabIndex={-1} sx={{ flex: 1, minHeight: 0, overflowY: "auto", "&:focus-visible": { outline: "none" } }}>
          <Box component="article" sx={{ width: "fit-content", maxWidth: "100%", mx: "auto", px: { xs: 2.5, md: 4 }, pt: { xs: 0.5, md: 5 }, pb: 8 }}>
            <Box sx={{ ...columns, alignItems: "center" }}>
              <Button onClick={onBack} startIcon={<ArrowLeftIcon size={18} aria-hidden />} sx={{ justifySelf: "start", ml: -1 }}>{back}</Button>
              <Typography variant="h1" sx={{ fontSize: { md: "3rem" }, mt: { xs: 1, md: 0 } }}>{title}</Typography>
            </Box>
            {children}
          </Box>
        </Box>
        <Box component="footer" sx={{ borderTop: 1, borderColor: "divider", pt: 0.5, pb: "calc(4px + env(safe-area-inset-bottom))" }}><Sender small sx={{ mx: "auto", mt: 0 }} /></Box>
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
