const v = (name) => `rgb(var(--${name}) / <alpha-value>)`

/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: { extend: { colors: { bg: v('bg'), surface: v('surface'), line: v('line'), ink: v('ink'), muted: v('muted') } } },
  plugins: [],
}
