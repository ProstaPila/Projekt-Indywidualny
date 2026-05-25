import { Navigate } from "react-router-dom";
import { useEffect, useState } from "react";

type Props = {
    children: React.ReactNode;
};

const ProtectedRoute = ({ children }: Props) => {
    const [loading, setLoading] = useState(true);
    const [authorized, setAuthorized] = useState(false);

    useEffect(() => {
        fetch("http://localhost:8080/validate", {
            credentials: "include",
        })
            .then((res) => {
                if (res.ok) {
                    setAuthorized(true);
                } else {
                    setAuthorized(false);
                }
            })
            .finally(() => setLoading(false));
    }, []);

    if (loading) return null;

    if (!authorized) {
        return <Navigate to="/login" replace />;
    }

    return <>{children}</>;
};

export default ProtectedRoute;