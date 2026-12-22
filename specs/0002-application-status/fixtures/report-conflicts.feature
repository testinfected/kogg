Feature: Report conflicts with foreign resources
  A component whose Deployment or Service would take the name of a resource
  that its Application doesn't control is not ready, and says which resource
  is in the way. The Application is stalled: it can't become ready until
  someone acts. Once that resource is gone, Kogg deploys the
  component.

  Scenario: A foreign Deployment keeps its component not ready
    Given the Deployment "web" created without Kogg, running "nginx:1.26"
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Application "shop" is not ready, with the reason "ResourceConflict" and a message containing "web"
    And the Application "shop" is stalled, with the reason "ResourceConflict"
    And the components of the Application "shop" are:
      | name | ready | message                                                        |
      | web  | false | Deployment "web" exists and the Application doesn't control it |

  Scenario: The component is deployed once the foreign Deployment is gone
    Given the Deployment "web" created without Kogg, running "nginx:1.26"
    And the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is stalled, with the reason "ResourceConflict"
    When the Deployment "web" is deleted
    Then the Application "shop" is ready
    And the Application "shop" is not stalled
    And the Deployments are:
      | name | image      | owner            |
      | web  | nginx:1.27 | Application/shop |
