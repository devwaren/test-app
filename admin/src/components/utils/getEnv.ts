export const getEnv = (variable: string): string | undefined => {
    const value = import.meta.env[variable];
    if (value === undefined) {
        console.warn(`Environment variable VITE_${variable} is not defined.`);
    }
    return value;
};
