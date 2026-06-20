
type ToastError = {
    (content?: string | number | bigint | boolean | {
        type: string | JSXElementConstructor<any>;
        props: unknown;
        key: string | null;
    })
}