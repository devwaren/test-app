import { arrayList, inputList } from "@/constants";
import { useStateForm } from "@/hooks";
import { Form } from "../Forms";
import { Field, FieldArray, Mapper } from "../Fields";
import { CloseButton, SubmitButton } from "../Buttons";
import { options } from "@/services";
import { useFileUpload } from "@/hooks/useFileUpload";

type Props = {
  onClose: React.Dispatch<React.SetStateAction<boolean>>;
};

export default function AddMovie2({ onClose }: Props) {
  const {
    uploadedImageUrl,
    prevImageLink,
    uploadedVideoUrl,
    prevVideoLink,
    uploadError,
    handleFileChange,
  } = useFileUpload("/api/v1/images", "", "/api/uploads/video");

  const { apiEndpoint, loading } = useStateForm(options.movie);

  const handleClose = () => onClose(false);

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex justify-center items-center">
      <div className="w-11/12 md:w-3/4 lg:w-1/2 bg-yellow-100 dark:bg-gray-600 rounded-lg shadow-lg text-black relative h-[60vh] max-h-[60vh] overflow-y-auto">
        {/* Header with Close Button */}
        <div className="border-b p-6 flex justify-between items-center">
          <CloseButton onClose={handleClose} />
        </div>

        {/* Form Submission */}
        <div>
          <h1 className="p-4 dark:text-white">
            Add New Radio Box Office Movie
          </h1>
          <Form className="p-6" apiEndpoint={apiEndpoint}>
            {({ register, errors }) => (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-4">
                <div className="space-y-2">
                  {/* Render input fields */}
                  <Mapper array={inputList}>
                    {item => (
                      <Field
                        key={item.name}
                        name={item.name}
                        label={item.label}
                        labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                        register={register}
                        errors={errors}
                        readonly={false}
                        className="border px-2 py-2 rounded dark:bg-gray-700 dark:text-white outline-none"
                      />
                    )}
                  </Mapper>
                </div>

                <div className="flex flex-col">
                  <div className="flex-grow">
                    {/* Render FieldArray items */}
                    <Mapper array={arrayList}>
                      {item => (
                        <FieldArray
                          key={item.name}
                          errors={errors}
                          label={item.label}
                          name={item.name}
                        />
                      )}
                    </Mapper>

                    {/* Movie Upload Input */}
                    <Field
                      name="movie_upload"
                      label="Movie Upload"
                      labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                      type="file"
                      errors={errors}
                      onChange={e => handleFileChange(e, "video")}
                    />

                    {/* Movie Image Upload Input */}
                    <Field
                      name="movie_image_upload"
                      label="Movie Image Upload"
                      labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                      type="file"
                      errors={errors}
                      onChange={e => handleFileChange(e, "image")}
                    />

                    {/* Display uploaded file URL for movie */}
                    <Field
                      name="movie_file"
                      label="Movie File"
                      type="text"
                      register={register}
                      errors={errors}
                      labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                      className="border px-2 py-2 rounded bg-gray-700 dark:text-white outline-none"
                      value={uploadedVideoUrl}
                    />

                    {/* Display uploaded file URL for movie image */}
                    <Field
                      name="movie_image"
                      label="Movie Image"
                      type="text"
                      errors={errors}
                      labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                      className="border px-2 py-2 rounded bg-gray-700 dark:text-white outline-none"
                      value={uploadedImageUrl}
                    />

                    {/* Video Preview */}
                    {prevVideoLink && (
                      <div className="mt-4">
                        <h2 className="text-gray-600 dark:text-gray-300">
                          Video Preview
                        </h2>
                        <video width="100%" controls>
                          <source src={prevVideoLink} type="video/mp4" />
                          Your browser does not support the video tag.
                        </video>
                      </div>
                    )}

                    {/* Image Preview */}
                    {prevImageLink && (
                      <div className="mt-4">
                        <h2 className="text-gray-600 dark:text-gray-300">
                          Image Preview
                        </h2>
                        <img
                          src={prevImageLink}
                          alt="Uploaded Movie Image"
                          className="max-w-full h-auto mt-2 rounded"
                        />
                      </div>
                    )}

                    {/* Upload error message */}
                    {uploadError && (
                      <p className="text-red-500">{uploadError}</p>
                    )}
                  </div>
                  <SubmitButton loading={loading} />
                </div>
              </div>
            )}
          </Form>
        </div>
      </div>
    </div>
  );
}
