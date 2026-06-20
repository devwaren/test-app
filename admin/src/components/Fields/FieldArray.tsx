import { useFieldArray, useFormContext } from "react-hook-form";

type FieldArrayProps = {
  name: string;
  label: string;
  errors: any;
};

export default function FieldArray({ name, label, errors }: FieldArrayProps) {
  const { control } = useFormContext();
  const { fields, append, remove } = useFieldArray({
    control,
    name,
  });

  return (
    <div className="flex justify-between items-center">
      <div className="flex-grow">
        <div className="flex items-center justify-between">
          <label className="dark:text-gray-300">{label}</label>
          <button
            type="button"
            onClick={() => append({ value: "" })}
            className="bg-green-700 text-white px-2 py-1 rounded mt-2 text-sm">
            + Add {label}
          </button>
        </div>
        {fields.map((field, index) => (
          <div key={field.id} className="flex gap-2 items-center mt-1">
            <input
              {...control.register(`${name}[${index}].value`, {
                required: `${label} is required`,
              })}
              defaultValue={""}
              className="border px-2 py-1 rounded flex-grow text-sm text-black"
              placeholder={`${label} `}
            />
            <button
              type="button"
              onClick={() => remove(index)}
              className="bg-red-500 text-white w-8 h-8 rounded">
              X
            </button>
          </div>
        ))}
        {errors[name] && (
          <span style={{ color: "red" }}>{errors[name]?.message}</span>
        )}
      </div>
    </div>
  );
}
