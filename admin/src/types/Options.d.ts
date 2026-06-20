
type Options = {
    api: `/api/${string}`;
    method: "post" | "put" | "delete" | "patch";
    key: string;
    notify: {
        onSuccess: string;
        onError: string;
    };
}