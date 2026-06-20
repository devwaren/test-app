import resolve from '@rollup/plugin-node-resolve';
import commonjs from '@rollup/plugin-commonjs';

export default {
    input: 'src/client.tsx',  // Main entry point for your application

    output: {
        dir: 'dist',  // Output directory for the bundled files
        format: 'esm',  // Use ECMAScript modules
        chunkFileNames: '[name]-[hash].js',  // Customize chunk file names with hashes to avoid name collisions
        manualChunks(id: string) {
            // Group all hooks into one chunk
            if (id.includes('src/hooks')) {
                return 'hooks';  // Bundle all hooks into a 'hooks' chunk
            }

            if (id.includes('src/pages')) {
                return 'pages';  // Bundle all pages into a 'pages' chunk
            }

            if (id.includes('src/routes')) {
                return 'routes';  // Bundle all components into a 'components' chunk
            }

            // Group all components into a separate chunk
            if (id.includes('src/components')) {
                return 'components'; // Bundle all components into a 'components' chunk
            }

            // You can add more conditions here for other parts of your application

            // Example: Group third-party libraries into a 'vendor' chunk
            if (id.includes('node_modules')) {
                return 'vendor'; // Bundle all third-party libraries into a 'vendor' chunk
            }

            // Return null if no specific chunking is needed
            return null;
        },
        chunkSizeWarningLimit: 1000, // 1000 KB (1 MB)
    },

    plugins: [
        resolve(),  // Resolves modules from node_modules
        commonjs(),  // Converts CommonJS modules to ES6 for Rollup to process
    ],


};
