
type InternalAxiosConfig = (config: InternalAxiosRequestConfig) => InternalAxiosRequestConfig;

type PromisedAxiosError = (error: AxiosError) => Promise<AxiosError>;