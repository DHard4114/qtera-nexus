import type { Config } from 'tailwindcss'
import forms from '@tailwindcss/forms'

export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50:  '#f0f4ff', 100: '#e0e9ff', 200: '#c0d3ff',
          300: '#93b3fd', 400: '#6089fa', 500: '#3d62f5',
          600: '#2644ea', 700: '#1e34cc', 800: '#1d2ca4', 900: '#1e2c82',
        },
        neutral: {
          0:   '#ffffff',  50:  '#f8fafc', 100: '#f1f5f9',
          200: '#e2e8f0',  300: '#cbd5e1', 400: '#94a3b8',
          500: '#64748b',  600: '#475569', 700: '#334155',
          800: '#1e293b',  900: '#0f172a', 950: '#020617',
        },
      },
      fontFamily: {
        sans: ['Geist', 'Inter', 'system-ui', 'sans-serif'],
        mono: ['Geist Mono', 'JetBrains Mono', 'monospace'],
      },
    },
  },
  plugins: [forms],
} satisfies Config