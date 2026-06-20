
/** @type {import('tailwindcss').Config} */

export default {
  darkMode: 'class',
  content: ['./src/**/*.{js,jsx,ts,tsx}', './index.html'],
  theme: {
    extend: {
      backgroundImage: {
        "shows-bg": "url('/be-magic.webp')",
        "hero-blog": "url('/rhianna.webp')",
        "niki-bg": "url('/bg/niki.webp')",
        "sb19-bg": "url('/bg/sb19.webp')",
        "snoopdogg-bg": "url('/bg/snoopdogg.webp')",
        "apt-bg": "url('/bg/apt.webp')",
        "jennie-mantra-bg": "url('/bg/jennie-mantra.webp')",
        "djkhaled-bg": "url('/bg/djkhaled.webp')",
        "girl-bg": "url('/bg/girl.webp')",
        "dj-bg": "url('/djs-bg.webp')",
        "concert-bg4": "url('/concerts/elybuendia.webp')",
        "cat-bg": "url('/LifeStyle/cat.webp')",
        "gym": "url('/LifeStyle/gym.webp')",
        "stone": "url('/djs/bg-stone.webp')",
        "pink-rose": "url('/bg/pink-rose.webp')",
        "emoji": "url('/magic-emoji.webp')",
        "contact": "url('/contact/contact.webp')",
        "magic": "url('/magic-emoji.webp')",
      },
      height: {
        'full-screen': '100vh',
      },
      width: {
        'recaptcha': '100%',
      },
      fontFamily: {
        "impact": ['Impact', 'sans-serif'],
      },
      keyframes: {
        slideIn: {
          "0%": {
            transform: "translateX(20px)",
            opacity: 0,
          },
          "100%": {
            transform: "translateX(0)",
            opacity: 1,
          },
        },
        heartbeat: {
          "0%, 100%": {
            transform: "scale(1)",
          },
          "30%": {
            transform: "scale(1.25)",
          },
          "50%": {
            transform: "scale(1.1)",
          },
        },
      },
      animation: {
        dominoSlideIn: 'slideIn 1.5s ease-out forwards',
        heartbeat: 'heartbeat 1.5s ease-in-out infinite',
      },
    },
    screens: {
      'sm': '640px',
      'md': '768px',
      'lg': '1024px',
      'xl': '1280px',
      '2xl': '1536px',
      '3xl': '1920px',
    },
  },
  plugins: [
    function ({ addUtilities }: {
      addUtilities: import('tailwindcss').Config['addUtilities']
    }) {
      addUtilities({
        '*': {
          '-ms-overflow-style': 'none', // For Internet Explorer and Edge
          'scrollbar-width': 'none', // For Firefox
        },
        '.scrollbar-hide::-webkit-scrollbar': {
          display: 'none', // For Chrome, Safari, and Opera
        },
        ".backdrop-glow": {
          backdropFilter: "brightness(150%) saturate(150%)",
          dropShadow: "0 0 10px rgba(255, 0, 0, 0.7)",
        },
      });
    },
  ],

};
