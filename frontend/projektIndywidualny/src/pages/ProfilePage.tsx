const ProfilePage = () => {

    const logout = () => {
        localStorage.removeItem("token");
        window.location.href = "/login";
    };

    return (
        <div>
            <h1>Profil użytkownika</h1>

            <p>To jest chroniona strona.</p>

            <button onClick={logout}>
                Wyloguj
            </button>
        </div>
    );
};

export default ProfilePage;