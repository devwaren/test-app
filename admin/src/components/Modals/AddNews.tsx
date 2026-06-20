import { options } from "@/services";
import { CloseButton, SubmitButton } from "../Buttons";
import { Form } from "../Forms";
import { useStateForm } from "@/hooks";
import { Field, FieldArray, Mapper } from "../Fields";
import { newsArray, newsList } from "@/constants";
import { useFileUpload } from "@/hooks/useFileUpload";

type Props = {
  onClose: React.Dispatch<React.SetStateAction<boolean>>;
};
export default function AddNews({ onClose }: Props) {
  const handleClose = () => onClose(false);
  const { apiEndpoint, loading } = useStateForm(options.addNews);
  const {
    uploadedImageUrl,
    prevImageLink,
    uploadError,
    handleFileChange: handleFileChangeOriginal,
  } = useFileUpload("/api/v1/images", "", "");

  const handleFileChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    handleFileChangeOriginal(event, "image");
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex justify-center items-center">
      <div className="w-11/12 md:w-3/4 lg:w-1/2 bg-yellow-100 dark:bg-gray-600 rounded-lg shadow-lg text-black relative h-[60vh] max-h-[60vh] overflow-y-auto">
        <div className="border-b p-4 flex justify-between items-center">
          <CloseButton onClose={handleClose} />
          <div className="dark:text-white">
            <p className="inline-flex gap-1 items-center">
              <span className="bx bx-news"></span>Add News
            </p>
          </div>
        </div>
        <Form apiEndpoint={apiEndpoint}>
          {({ register, errors }) => (
            <div className="my-2 grid grid-cols-2 gap-6 p-4">
              <div>
                <Mapper array={newsList}>
                  {item => (
                    <Field
                      key={item.name}
                      name={item.name}
                      label={item.label}
                      register={register}
                      errors={errors}
                      type="text"
                      labelClassName="text-gray-500 dark:text-gray-300"
                      className="text-black px-2 py-1 rounded my-2"
                    />
                  )}
                </Mapper>
                <SubmitButton loading={loading} />
              </div>
              <div>
                <Mapper array={newsArray}>
                  {item => (
                    <FieldArray
                      key={item.name}
                      name={item.name}
                      label={item.label}
                      errors={errors}
                    />
                  )}
                </Mapper>
                <Field
                  name="news_image_upload"
                  label="Show Image Upload"
                  labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                  type="text"
                  errors={errors}
                  onChange={handleFileChange}
                />

                <Field
                  name="news_image"
                  label="News Image"
                  type="text"
                  register={register}
                  errors={errors}
                  labelClassName="mb-1 text-gray-500 dark:text-gray-300 text-sm"
                  className="border px-2 py-1 rounded bg-gray-700 dark:text-white outline-none"
                  value={uploadedImageUrl}
                  readonly
                />

                {prevImageLink && (
                  <div className="mt-4">
                    <h2 className="text-gray-600 dark:text-gray-300">
                      Image Preview
                    </h2>
                    <img
                      src={prevImageLink}
                      alt="Uploaded News Image"
                      className="max-w-full h-auto mt-2 rounded"
                    />
                  </div>
                )}

                {uploadError && <p className="text-red-500">{uploadError}</p>}
              </div>
            </div>
          )}
        </Form>
      </div>
    </div>
  );
}
