import { HTTP_RESPONSES } from "@/constants";
import axios, { AxiosInstance, AxiosError, InternalAxiosRequestConfig } from "axios";

// Set base URL depending on environment
const baseURL =
    import.meta.env.MODE === "production"
        ? "https://demo-magic899.up.railway.app"
        : "http://localhost:8081";

// Create Axios instance
export const axiosInstance: AxiosInstance = axios.create({
    baseURL: baseURL,
    withCredentials: true, // Send cookies for cross-origin requests
});

// Add request interceptor
axiosInstance.interceptors.request.use(
    (config: InternalAxiosRequestConfig) => {
        // Ensure headers are set correctly
        config.headers.set("Accept", "application/json");

        // Dynamically set Content-Type based on request type
        if (config.data instanceof FormData) {
            // If it's FormData, leave it to Axios to set the correct Content-Type
            // No need to manually set Content-Type for FormData
        } else {
            // For other types of requests, set the Content-Type to application/json
            config.headers.set("Content-Type", "application/json");
        }

        return config;
    },
    (error: AxiosError) => {
        console.error("Request error:", error.message);
        return Promise.reject(error);
    }
);

// Add response interceptor
axiosInstance.interceptors.response.use(
    (response) => response,
    (error: AxiosError) => {
        if (error.response) {
            const { status, data } = error.response;

            if (status === HTTP_RESPONSES.SERVER_ERROR) {
                console.error({
                    message: "Error",
                    description: "Server error occurred!",
                    details: data,
                });
            } else {
                console.error({
                    message: "Request failed",
                    status,
                    details: data,
                });
            }
        } else {
            console.error("Network or unexpected error:", error.message);
        }

        return Promise.reject(error);
    }
);

export { axiosInstance as httpClient };
