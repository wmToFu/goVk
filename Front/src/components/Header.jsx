import { Link } from "react-router-dom";

export default function Header(){

    return(

        <header className="header">

            <h2>Messenger</h2>

            <nav>

                <Link to="/profile">

                    <button>Профиль</button>

                </Link>

            </nav>

        </header>

    );

}