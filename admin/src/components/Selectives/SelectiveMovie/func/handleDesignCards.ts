
export const designCards = (key: string): string | void => {
    switch (key) {
        case "title":
            return "col-span-1";
        case "content":
            return "col-span-3";
        case "cast":
            return "col-span-3";
    }
};