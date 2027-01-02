/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./web/**/*.templ", "./web/**/*.html"],
  safelist: ["htmx-indicator", "htmx-request"],
  theme: {
    extend: {
      colors: {
        ink: {
          950: "#07090d",
          900: "#0c1017",
          800: "#121826",
          700: "#1b2436",
        },
        go: {
          400: "#5fd4f0",
          500: "#00add8",
          600: "#0090b5",
        },
      },
      fontFamily: {
        sans: [
          "ui-sans-serif",
          "system-ui",
          "-apple-system",
          "Segoe UI",
          "sans-serif",
        ],
        mono: [
          "ui-monospace",
          "SFMono-Regular",
          "Menlo",
          "Consolas",
          "monospace",
        ],
      },
      boxShadow: {
        glow: "0 0 80px rgba(0, 173, 216, 0.18)",
      },
    },
  },
  plugins: [],
};
