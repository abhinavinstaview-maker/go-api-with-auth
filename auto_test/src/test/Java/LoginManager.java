import io.restassured.response.Response;

import static io.restassured.RestAssured.*;

public class LoginManager {

    private static String accessToken;

    public static String getAccessToken() {

        if (accessToken == null) {
            login();
        }

        return accessToken;
    }

    private static void login() {

        Response response =
                given()
                        .contentType("application/json")
                        .body("{\"username\":\"admin\",\"password\":\"password\"}")
                        // .body("""
                        // {
                        //   "username":"admin",
                        //   "password":"password"
                        // }
                        // """)
                        .post("/login");

        System.out.println("POST /login -> " + response.statusCode());

        if (response.statusCode() != 200) {
            throw new RuntimeException("Login failed: " + response.asString());
        }

        accessToken = response.jsonPath().getString("access_token");
    }
}
