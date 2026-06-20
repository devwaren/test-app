import { useHttp } from "@/hooks/useHttp"
import { useAuthStore } from "@/stores"
import { toast } from "react-toastify"


export const useAuthService = () => {

    const { httpClient, handleApiError } = useHttp()
    const { SET_USER, SET_TOKEN } = useAuthStore()

    const authCredentials: AuthCredentials = async (credentials, setLoading) => {
        return await httpClient
            .post<LoginResponse>('/v1/users/loginpanel', credentials)
            .then((res) => {
                const { user, token } = res.data
                SET_USER(user)
                SET_TOKEN(token)

                toast.success('Authenticated! Redirecting you to dashboard', { autoClose: 5000 })

                setTimeout(() => {
                    window.location.href = '/dashboard'
                }, 1500)

            }).catch((error) => {
                handleApiError(error)
                setLoading(false)
                console.error(error)
                toast.error('Authentication failed! Please try again', { autoClose: 5000 })
            })
    }

    const unauthenticatedCredentials = async () => {
        return await httpClient
            .post("/auth/logout", null)
            .then((res) => {
                console.log(res)
            })
            .catch((error) => {
                handleApiError(error)
            })
    }

    return {
        authCredentials,
        unauthenticatedCredentials
    }
}

