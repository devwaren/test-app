import { useNewMutation } from "@/hooks";
import { NetworkEndpoint } from "@/types/NetworkEndpoint";
import { useForm, FormProvider } from "react-hook-form";

type Props = {
  children: (formMethods: { register: any; errors: any }) => React.ReactNode;
  className?: string;
  apiEndpoint: NetworkEndpoint;
  debug?: boolean;
};

export default function Form({
  apiEndpoint,
  children,
  className,
  debug,
}: Props) {
  const methods = useForm();
  const {
    handleSubmit,
    formState: { errors },
  } = methods;

  const mutate = useNewMutation(apiEndpoint);

  const onSubmit = async (data: any) => {
    const transformedData = Object.keys(data).reduce(
      (acc, key) => {
        if (
          Array.isArray(data[key]) &&
          data[key].every(
            (item: any) => typeof item === "object" && "value" in item
          )
        ) {
          // Convert { value: string }[] to string[]
          acc[key] = data[key].map((item: { value: string }) => item.value);
        } else if (key === "rating") {
          // Convert rating to a number
          acc[key] = parseFloat(data[key]) || 0;
        } else {
          acc[key] = data[key]; // Keep other fields unchanged
        }
        return acc;
      },
      {} as Record<string, any>
    );

    if (debug) {
      console.log("Form data:", transformedData);
    }

    mutate.mutate(transformedData);
  };

  return (
    <FormProvider {...methods}>
      {" "}
      {/* Wrap children with FormProvider */}
      <form onSubmit={handleSubmit(onSubmit)} className={className}>
        {children({ register: methods.register, errors })}
      </form>
    </FormProvider>
  );
}
