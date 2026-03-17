import io.restassured.response.Response;
import org.testng.annotations.Test;
import static io.restassured.RestAssured.*;

public class UserFlowTest extends BaseTest {

    private static int createdUserId;

    @Test(priority = 1)
    public void createUserTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .contentType("application/json")
                        .body("{\"name\":\"AutomationUser\"}")
                        .post("/users");

        System.out.println("POST /users -> " + response.statusCode());

        if (response.statusCode() != 201) {
            throw new RuntimeException("User creation failed: " + response.asString());
        }

        createdUserId = response.jsonPath().getInt("id");
    }

    @Test(priority = 2)
    public void getUserByIdTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .get("/users/" + createdUserId);

        System.out.println("GET /users/" + createdUserId + " -> " + response.statusCode());
    }

    @Test(priority = 3)
    public void getAllUsersTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .get("/users");

        System.out.println("GET /users -> " + response.statusCode());
    }

    @Test(priority = 4)
    public void deleteUserTest() {

        String token = LoginManager.getAccessToken();

        Response response =
                given()
                        .header("Authorization", "Bearer " + token)
                        .delete("/users/" + createdUserId);

        System.out.println("DELETE /users/" + createdUserId + " -> " + response.statusCode());
    }

}
