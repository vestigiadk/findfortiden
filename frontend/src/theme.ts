import { createTheme } from "@mui/material/styles";

export const ink = "#1d2b2a";
export const line = "#cfd6cf";

export const theme = createTheme({
  palette: {
    primary: { main: "#24564f", contrastText: "#ffffff" },
    text: { primary: ink, secondary: "#4e5d5a" },
    background: { default: "#f4f6f3", paper: "#fbfcfa" },
    divider: line,
  },
  shape: { borderRadius: 6 },
  typography: {
    fontFamily: "'Hanken Grotesk Variable', system-ui, sans-serif",
    h1: { fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: "2.375rem", lineHeight: 1.05 },
    h2: { fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: "1.5rem", lineHeight: 1.15 },
    body1: { fontSize: "1rem", lineHeight: 1.5 },
    body2: { fontSize: "0.9375rem", lineHeight: 1.45 },
    button: { textTransform: "none", fontWeight: 600, fontSize: "0.9375rem" },
  },
  components: {
    MuiCssBaseline: {
      styleOverrides: {
        "html, body, #root": { height: "100%" },
        body: { overflow: "hidden" },
        ":focus-visible": { outline: `3px solid #e0a400`, outlineOffset: 2 },
        "@media (prefers-reduced-motion: reduce)": { "*": { transition: "none !important", animation: "none !important" } },
      },
    },
    MuiButton: { defaultProps: { disableElevation: true }, styleOverrides: { root: { minHeight: 44 } } },
    MuiButtonBase: { defaultProps: { disableRipple: true }, styleOverrides: { root: { fontFamily: "inherit" } } },
    MuiInputBase: { styleOverrides: { input: { "&::placeholder": { color: "#4e5d5a", opacity: 1 } } } },
  },
});
