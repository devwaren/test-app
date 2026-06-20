import { useStateForm } from "@/hooks";
import { options } from "@/services";
import { CloseButton, SubmitButton } from "../Buttons";
import { Form } from "../Forms";
import { Field, FieldArray, Mapper } from "../Fields";
import { magicArray, magicList } from "@/constants";

type Props = {
  onClose: React.Dispatch<React.SetStateAction<boolean>>;
};
export default function AddMagicVideos({ onClose }: Props) {
  const { apiEndpoint, loading } = useStateForm(options.magicVideos);
  const handleToggle = () => apiEndpoint && onClose(false);

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex justify-center items-center">
      <div className="w-11/12 md:w-3/4 lg:w-1/2 bg-yellow-100 dark:bg-gray-600 rounded-lg shadow-lg text-black relative h-[60vh] max-h-[60vh] overflow-y-auto">
        <CloseButton onClose={handleToggle} />
        <div className="p-4 dark:text-white">
          <p className="inline-flex gap-2">
            <span className="bx bxl-youtube text-2xl text-red-400"></span> Add
            Magic Youtube Videos
          </p>
          <div className="border-b mt-2 border-gray-400"></div>
          <Form apiEndpoint={apiEndpoint}>
            {({ register, errors }) => (
              <div className="my-2 grid grid-cols-2 gap-6">
                <div>
                  <Mapper array={magicList}>
                    {item => (
                      <Field
                        key={item.name}
                        name={item.name}
                        label={item.label}
                        register={register}
                        errors={errors}
                        type="text"
                        labelClassName="text-gray-500 dark:text-gray-300"
                        className="text-black px-4 py-1 rounded my-2"
                      />
                    )}
                  </Mapper>
                </div>
                <div>
                  <Mapper array={magicArray}>
                    {item => (
                      <FieldArray
                        key={item.name}
                        name={item.name}
                        label={item.label}
                        errors={errors}
                      />
                    )}
                  </Mapper>
                </div>
                <div>
                  <SubmitButton
                    loading={loading}
                    className="bg-yellow-300 dark:text-black rounded-md"
                  />
                </div>
              </div>
            )}
          </Form>
        </div>
      </div>
    </div>
  );
}
