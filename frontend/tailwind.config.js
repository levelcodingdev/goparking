/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#15171a',
        mist: '#f6f7f9',
        line: '#e4e7ec',
        brand: '#0f766e',
        'brand-dark': '#115e59',
      },
      boxShadow: {
        soft: '0 16px 50px rgba(21, 23, 26, 0.08)',
      },
    },
  },
  plugins: [],
};
