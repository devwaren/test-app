
export const conditionTitles = (key: string): string => {
    switch (key) {
        case "movie_image":
            return "Image";
        case "movie_file":
            return "Video";
        case "content":
            return "Synopsis";
        default:
            return key;
    }
};