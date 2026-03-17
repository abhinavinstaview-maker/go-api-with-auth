import io.restassured.response.Response;
import org.testng.annotations.Test;
import static io.restassured.RestAssured.*;

public class NegativeUserTest extends BaseTest {

    @Test
    public void invalidTokenTest() {

        Response response =
                given()
                        .header("Authorization", "Bearer invalidtoken")
                        .get("/users");

        System.out.println("GET /users with invalid token -> " + response.statusCode());
    }

    @Test
    public void userNotFoundTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .get("/users/9999");

        System.out.println("GET /users/9999 -> " + response.statusCode());
    }

    @Test
    public void createUserWithoutNameTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .contentType("application/json")
                        .body("{}")
                        .post("/users");

        System.out.println("POST /users invalid body -> " + response.statusCode());
    }
}
