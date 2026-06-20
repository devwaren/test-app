import { cyclicRefRemover } from "@/components";
import { useNewQuery } from "./useNewQuery";

const useFetchDjs = (id?: string) => {
    const { data, isLoading, isError } = useNewQuery<{ djs: DJ[] }>({
        key: "djs",
        api: "/api/v1/djs",
        id,
    });

    const djs = cyclicRefRemover(data?.djs) || [];

    return { djs, isLoading, isError };
};

export { useFetchDjs };