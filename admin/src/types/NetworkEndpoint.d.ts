type HttpMethod = "put" | "post" | "delete" | "patch";

export type NetworkEndpoint = {
    api: string;
    method: HttpMethod;
    key: string;
    onSuccess?: (data: T) => void;
    onError?: (error: T) => void;
};