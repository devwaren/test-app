import { Form } from "@/components";
import { Link } from "@tanstack/react-router";
import { AnimatePresence, motion } from "framer-motion";

type Props = {};

export default function Forgotpassword({}: Props) {
  const fadeInOutVariants: Variants = {
    hidden: { opacity: 0, y: 20 },
    visible: { opacity: 1, y: 0, transition: { duration: 0.5 } },
    exit: { opacity: 0, y: -20, transition: { duration: 0.5 } },
  };

  return (
    <div className="bg-magic bg-cover bg-no-repeat w-full h-screen grid place-items-center">
      <div className="w-full h-full bg-gradient-to-tl from-[rgba(0,0,0,1)] to-[rgba(253,224,71,0.5)] backdrop-blur-sm absolute top-0 left-0">
        <div className="z-10 left-0 fixed overflow-y-auto bg-black">
          <div className="w-full lg:w-[40em] h-screen text-white p-8 lg:p-16 flex justify-around items-start flex-col">
            <motion.div
              initial={{ opacity: 0, y: -20 }}
              animate={{ opacity: 1, y: 0, transition: { duration: 0.7 } }}
              className="flex items-center gap-5 font-impact mb-2">
              <img src="/magic.jpg" alt="magic logo" className="w-32" />
              <div>
                <h1 className="text-3xl md:text-4xl lg:text-5xl font-bold mt-4 bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent">
                  Admin Panel
                </h1>
              </div>
            </motion.div>

            {/* Form */}

            <AnimatePresence mode="wait">
              <motion.div
                key={"forgot-password"}
                variants={fadeInOutVariants}
                initial="hidden"
                animate="visible"
                exit="exit"
                className="w-full">
                <h2 className="text-2xl md:text-3xl lg:text-3xl font-bold bg-gradient-to-tr from-yellow-400 to-white bg-clip-text text-transparent font-impact mb-6">
                  Forgot Password
                </h2>
                <p className="text-lg font-semibold">Forgot your password?</p>
                <p className="text-gray-300 my-2 text-md">
                  Thank you for choosing Magic 89.9. Please Enter your email to
                  reset your password.
                </p>

                <Form
                  onSubmit={e => e.preventDefault()}
                  className="flex flex-col gap-4">
                  <div className="flex flex-col gap-2">
                    <label htmlFor="email">Email</label>
                    <input
                      type="email"
                      name="email"
                      id="email"
                      className="p-2 bg-transparent border border-gray-600 rounded-md placeholder-gray-400 outline-none"
                      placeholder="Enter Email or Username"
                    />
                  </div>

                  <div>
                    <button className="bg-yellow-400 text-black p-2 rounded-md w-full animate-pulse hover:bg-yellow-600">
                      <p>
                        <span className="bx bxs-key mr-2"></span>
                        Send Reset Link
                      </p>
                    </button>

                    <p className="text-gray-400 my-2 text-md">
                      Remembered your password?{" "}
                      <Link
                        to="/auth/login"
                        className="text-yellow-400 hover:text-yellow-600">
                        Login
                      </Link>
                    </p>
                  </div>
                </Form>
                <div className="flex flex-col text-center gap-2 md:flex-row md:text-left justify-between w-full text-sm py-4 text-gray-400">
                  <p>
                    &copy; {new Date().getFullYear()} Magic 89.9. All rights
                    reserved.
                  </p>
                  <p>
                    Powered by.{" "}
                    <span className="uppercase text-blue-400 font-semibold">
                      SD Solution Inc.
                    </span>
                  </p>
                </div>
              </motion.div>
            </AnimatePresence>
          </div>
        </div>
      </div>
    </div>
  );
}
