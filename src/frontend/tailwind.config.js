/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        primary: '#2ea44f', // GuyHub主题绿色
        dark: '#0d1117', // 深色背景
      },
    },
  },
  plugins: [],
  darkMode: 'class',
}
