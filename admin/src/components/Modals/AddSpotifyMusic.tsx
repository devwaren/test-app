import { options } from "@/services";
import { CloseButton, SubmitButton } from "../Buttons";
import { Form } from "../Forms";
import { Field, FieldArray, Mapper } from "../Fields";
import { musicArray, musicList } from "@/constants";
import { useStateForm } from "@/hooks";
import { useFileUpload } from "@/hooks/useFileUpload";

type Props = {
  onClose: React.Dispatch<React.SetStateAction<boolean>>;
};

export default function AddSpotifyMusic({ onClose }: Props) {
  const handleClose = () => onClose(false);
  const { apiEndpoint, loading } = useStateForm(options.music);

  const {
    uploadedImageUrl,
    prevImageLink,
    prevMusicLink,
    uploadedMusicUrl,
    uploadError,
    handleFileChange,
  } = useFileUpload("/api/v1/images", "/api/uploads/music", "");

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex justify-center items-center">
      <div className="w-11/12 md:w-3/4 lg:w-1/2 bg-yellow-100 dark:bg-gray-600 rounded-lg shadow-lg text-black relative h-[60vh] max-h-[60vh] overflow-y-auto">
        <CloseButton onClose={handleClose} />
        <div className="p-4 dark:text-white">
          <p>
            <span className="bx bxl-spotify"></span>Add Spotify Music
          </p>
          <div className="border-b mt-2 border-gray-400"></div>
          <Form apiEndpoint={apiEndpoint}>
            {({ register, errors }) => (
              <div className="my-2 grid grid-cols-2 gap-6">
                <div>
                  <Mapper array={musicList}>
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
                </div>
                <div>
                  <Mapper array={musicArray}>
                    {item => (
                      <FieldArray
                        key={item.name}
                        name={item.name}
                        label={item.label}
                        errors={errors}
                      />
                    )}
                  </Mapper>

                  {/* Music and Image uploader */}

                  <Field
                    name="music_url_upload"
                    label="Music URL"
                    labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                    type="file"
                    errors={errors}
                    onChange={e => handleFileChange(e, "mp3")}
                  />
                  <Field
                    name="music_image_upload"
                    label="Music Image"
                    labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                    type="file"
                    errors={errors}
                    onChange={e => handleFileChange(e, "image")}
                  />

                  {/* Preview */}

                  <Field
                    name="music_url"
                    label="Music URL"
                    type="text"
                    register={register}
                    errors={errors}
                    labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                    className="border px-2 py-2 rounded bg-gray-700 dark:text-white outline-none"
                    value={uploadedMusicUrl}
                  />

                  {/* Display uploaded file URL for movie image */}
                  <Field
                    name="music_image"
                    label="Music Image"
                    type="text"
                    errors={errors}
                    labelClassName="mb-1 text-gray-500 dark:text-gray-300"
                    className="border px-2 py-2 rounded bg-gray-700 dark:text-white outline-none"
                    value={uploadedImageUrl}
                  />

                  {/* Mp3 Preview Player */}

                  {prevMusicLink && (
                    <div className="mt-4">
                      <h2 className="text-gray-600 dark:text-gray-300 my-2">
                        Mp3 Preview
                      </h2>
                      <audio controls src={prevMusicLink} />
                    </div>
                  )}

                  {/* Upload Error Message */}
                  {uploadError && <p className="text-red-500">{uploadError}</p>}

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
