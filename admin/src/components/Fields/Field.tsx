import React from "react";

type FieldProps = {
  name: string;
  label: string;
  register: Function;
  errors?: any;
  type?: string;
  labelClassName?: string;
  className?: string;
  onChange?: React.ChangeEventHandler<HTMLInputElement>;
  value?: string;
  readonly?: boolean;
};

const Field: React.FC<Partial<FieldProps>> = ({
  name,
  label,
  register,
  errors,
  type,
  labelClassName,
  className,
  onChange,
  value,
  readonly = false,
}) => {
  const handleChange: React.ChangeEventHandler<HTMLInputElement> = e => {
    if (onChange) {
      onChange(e);
    }
  };

  return (
    <div className="flex flex-col">
      <label htmlFor={name} className={labelClassName}>
        {label}
      </label>
      <input
        {...(register && register(name, { required: `${label} is required` }))}
        type={type || "text"}
        id={name}
        className={className}
        onChange={handleChange}
        value={value}
        readOnly={readonly}
      />
      {errors?.[name!] && (
        <span style={{ color: "red" }}>{errors[name!]?.message}</span>
      )}
    </div>
  );
};

export default Field;
