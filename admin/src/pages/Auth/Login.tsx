import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Form } from "@/components";
import { Controller, useForm } from "react-hook-form";
import { useAuthService } from "@/services";

type Props = {};

export default function Login({}: Props) {
  const [passwordVisible, setPasswordVisible] = useState(false);
  const [isRegister, setIsRegister] = useState(false);
  const { control, handleSubmit, reset } = useForm<CredentialAuth>();
  const { authCredentials } = useAuthService();
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const togglePasswordVisibility = () => {
    setPasswordVisible(prev => !prev);
  };

  const fadeInOutVariants = {
    hidden: { opacity: 0, y: 20 },
    visible: { opacity: 1, y: 0, transition: { duration: 0.5 } },
    exit: { opacity: 0, y: -20, transition: { duration: 0.5 } },
  };

  const onFormSubmit = async (formData: CredentialAuth): Promise<void> => {
    setLoading(true);
    try {
      await authCredentials(formData, setLoading);
      reset(); // Reset the form fields after successful submission
    } catch (error) {
      setError(error as string);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-magic bg-cover bg-no-repeat w-full h-screen grid place-items-center">
      {/* Gradient overlay */}
      <div className="w-full h-full bg-gradient-to-tl from-[rgba(0,0,0,1)] to-[rgba(253,224,71,0.5)] backdrop-blur-sm absolute top-0 left-0"></div>
      <div className="z-10 left-0 fixed overflow-y-auto bg-black">
        <div className="w-full lg:w-[40em] h-screen text-white p-8 lg:p-16 flex justify-between items-start flex-col">
          {/* Header Section */}
          <motion.div
            initial={{ opacity: 0, y: -20 }}
            animate={{ opacity: 1, y: 0, transition: { duration: 0.7 } }}
            className="flex items-center gap-5 font-impact mb-2">
            <img src="/magic.webp" alt="magic logo" className="w-32" />
            <div>
              <h1 className="text-3xl md:text-4xl font-bold mt-4 bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent">
                Admin Panel
              </h1>
              <p>version 1.0.5</p>
            </div>
          </motion.div>

          {/* Form Section */}
          <AnimatePresence mode="wait">
            <motion.div
              key={isRegister ? "register" : "login"}
              variants={fadeInOutVariants}
              initial="hidden"
              animate="visible"
              exit="exit"
              className="w-full">
              <h2 className="text-2xl md:text-3xl lg:text-3xl font-bold bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent font-impact mb-6">
                {isRegister ? "Register" : "Login"}
              </h2>
              <p className="text-lg font-semibold">
                {isRegister ? "Register" : "Login"} to your account
              </p>
              {<p className="text-red-400 text-sm md:text-md">{error}</p>}
              <p className="text-gray-300 my-2 text-md">
                Thank you for choosing Magic 89.9. Please{" "}
                {isRegister ? "register" : "login"} to access your needs here.
              </p>

              <Form
                onSubmit={handleSubmit(onFormSubmit)}
                className="flex flex-col gap-4">
                {isRegister && (
                  <div className="flex flex-col gap-2">
                    <label htmlFor="code">Access Code</label>
                    <p className="text-yellow-400 text-sm md:text-md">
                      Note: You can get access code from [ Admin or Developer ]
                    </p>
                    <Controller
                      name="code"
                      defaultValue=""
                      control={control}
                      render={({ field }) => (
                        <input
                          type="text"
                          {...field}
                          className="p-2 bg-transparent border border-gray-600 rounded-md placeholder-gray-400 outline-none"
                          placeholder="Enter Access Code"
                        />
                      )}
                    />
                  </div>
                )}
                <div className="flex flex-col gap-2">
                  <label htmlFor="email">Username</label>
                  <Controller
                    name="email"
                    defaultValue=""
                    control={control}
                    render={({ field }) => (
                      <input
                        type="email"
                        {...field}
                        className="p-2 bg-transparent border border-gray-600 rounded-md placeholder-gray-400 outline-none"
                        placeholder="Enter Email or Username"
                      />
                    )}
                  />
                </div>
                <div className="flex flex-col gap-2">
                  <label htmlFor="password">Password</label>
                  <div className="relative">
                    <Controller
                      name="password"
                      defaultValue=""
                      control={control}
                      render={({ field }) => (
                        <input
                          type={passwordVisible ? "text" : "password"}
                          {...field}
                          className="p-2 bg-transparent border border-gray-600 rounded-md placeholder-gray-400 outline-none w-full"
                          placeholder="Enter Password"
                        />
                      )}
                    />
                    <i
                      className={`bx ${
                        passwordVisible ? "bx-hide" : "bx-show"
                      } text-gray-400 absolute right-3 cursor-pointer top-1/2 transform -translate-y-1/2`}
                      onClick={togglePasswordVisibility}></i>
                  </div>
                </div>
                {!isRegister && (
                  <div className="text-gray-400 flex justify-between">
                    <div className="flex items-center">
                      <input type="checkbox" name="remember" className="mr-2" />
                      <p>Remember me?</p>
                    </div>
                    <Link
                      to="/auth/forgot-password"
                      className="text-yellow-400">
                      Forgot Password?
                    </Link>
                  </div>
                )}
                <div>
                  <button
                    className="bg-yellow-400 text-black p-2 rounded-md w-full animate-pulse hover:bg-yellow-600"
                    disabled={loading}>
                    <p>
                      <span className="bx bxs-user mr-2"></span>
                      {loading
                        ? "Loading..."
                        : isRegister
                          ? "Register"
                          : "Login"}
                    </p>
                  </button>
                </div>
                <div>
                  <p className="text-gray-400 text-center">
                    {isRegister
                      ? "Already have an account?"
                      : "Don't have an account?"}{" "}
                    <button
                      className="text-yellow-400"
                      onClick={() => {
                        setIsRegister(prev => !prev);
                        reset(); // Reset form fields on mode switch
                        setError(null); // Clear error message
                      }}>
                      {isRegister ? "Login" : "Register"}
                    </button>
                  </p>
                </div>
              </Form>
            </motion.div>
          </AnimatePresence>
          <div className="flex flex-col text-center gap-2 md:flex-row md:text-left justify-between w-full text-sm py-4 text-gray-400">
            <p>
              &copy; {new Date().getFullYear()} Magic 89.9. All rights reserved.
            </p>
            <p>
              Powered by.{" "}
              <span className="uppercase text-blue-400 font-semibold">
                Railway
              </span>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
