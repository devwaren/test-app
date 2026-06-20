import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchNews = (id?: string) => {
    const { data, isLoading, isError } = useNewQuery<{ news: News[] }>({
        key: "news",
        api: "/api/v1/news",
        id,
    });

    const news = cyclicRefRemover(data?.news) || [];

    return { news, isLoading, isError };
};

export { useFetchNews };