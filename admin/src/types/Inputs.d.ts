type Inputs =
    | "text"
    | "password"
    | "email"
    | "number"
    | "tel"
    | "textarea"
    | "select"
    | "radio"
    | "checkbox"
    | "file"
    | "date"
    | "time"
    | "datetime-local"
    | "hidden"
    | "color"
    | "range"
    | "search"
    | "url"
    | "month"
    | "week"
    | "image"
    | "button"
    | "reset"
    | "submit"
    | "select-multiple"
    | "select-one"
    | "tel"
    | "time"
    | "url";

type List = {
    name: string;
    label: string;
};

type FieldProps = {
    name: string;
    label: string;
    register: any;
    errors: any;
    type: Inputs;
    labelClassName: string;
    className: string;
    value?: string;
    onChange?: (event: React.ChangeEvent<HTMLInputElement>) => void;
};
