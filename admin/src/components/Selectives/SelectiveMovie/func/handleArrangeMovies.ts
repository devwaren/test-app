import { rearrangedFields } from "@/constants";


export const handleArrangeMovies = (filteredMovie: [string, string | number | string[] | Date][]) => {
    const arrangedFilteredMovie = filteredMovie.sort((a, b) => {
        const indexA = rearrangedFields.indexOf(a[0]);
        const indexB = rearrangedFields.indexOf(b[0]);
        return indexA - indexB;
    });

    return arrangedFilteredMovie
}