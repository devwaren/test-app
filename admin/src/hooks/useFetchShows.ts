import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchShows = (id?: string) => {
    const { data, isLoading, isError } = useNewQuery<{ shows: Show[] }>({
        key: "shows",
        api: "/api/v1/shows",
        id,
    });

    const shows = cyclicRefRemover(data?.shows) || [];

    return { shows, isLoading, isError };
};

export { useFetchShows };