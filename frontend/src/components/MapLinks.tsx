import { Button } from "@mui/material";
import { InfoIcon, UserIcon } from "@phosphor-icons/react";
import { Link, useLocation } from "react-router";
import { useAccount } from "../account";
import { Appearance } from "./Appearance";

/** Knapperne oven på kortet ser ens ud. */
export const mapButton = { height: 44, minWidth: 44, whiteSpace: "nowrap", color: "text.primary", bgcolor: "background.raised", border: "2px solid", borderColor: "text.primary", "&:hover": { bgcolor: "background.hover" } } as const;

/** Den side, man står på, er vendt om i farverne. */
const current = { "&[aria-current]": { color: "background.paper", bgcolor: "text.primary" } } as const;

/** Vejen til kontoen og til siden om guiden. Silhuetten er udfyldt, når man er logget ind. */
export function MapLinks() {
  const { search, pathname: here } = useLocation();
  const account = useAccount();
  const link = (pathname: string, name: string, icon: React.ReactNode) => (
    <Button component={Link} to={{ pathname, search }} aria-label={name} title={name} aria-current={pathname === here ? "page" : undefined} sx={{ ...mapButton, ...current, p: 0 }}>{icon}</Button>
  );
  return <>
    <Appearance />
    {account.enabled && link("/konto", account.data === null ? "Log ind" : "Din konto", <UserIcon size={24} weight={account.data ? "fill" : "regular"} aria-hidden />)}
    {link("/om", "Om guiden", <InfoIcon size={24} aria-hidden />)}
  </>;
}
