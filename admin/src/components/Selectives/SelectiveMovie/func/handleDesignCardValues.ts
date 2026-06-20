
export const designCardValues = (key: string): string | void => {
    switch (key) {
        case "content":
            return "grid gap-2";
        case "cast":
            return "grid grid-cols-3";
        default:
            return "col-span-1";
    }
};