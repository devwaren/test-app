import { useHttp } from "@/hooks";


type Account = {
    email: string;
    password: string;
};

export const authAccess = async ({ email, password }: Account) => {
    const { httpClient } = useHttp();

    try {
        // Sending the login request with the email and password
        const res = await httpClient.post('/v1/users/login', {
            email,
            password
        },
            {
                headers: {
                    "Content-Type": "application/json",
                },
            }
        );

        // If the response is successful, handle the token and user data
        if (res.status === 200) {
            const { token, user } = res.data;



            // Return the response data (token and user info)
            return { token, user };
        } else {
            // Handle error if login is unsuccessful
            console.error("Login failed:", res.data.error);
            return null;
        }
    } catch (error) {
        // Handle network or unexpected errors
        console.error("Error during login:", error);
        return null;
    }
}
