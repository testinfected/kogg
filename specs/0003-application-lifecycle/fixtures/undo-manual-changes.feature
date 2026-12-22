Feature: Undo changes made by hand
  The Application describes what runs. When someone changes or deletes one
  of its resources by hand, Kogg puts it back without the Application being
  applied again.

  @wip
  Scenario: A Deployment changed by hand is put back
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is ready
    When someone changes the image of the Deployment "web" to "nginx:1.26"
    Then the Deployments are:
      | name | image      | owner            |
      | web  | nginx:1.27 | Application/shop |

  @wip
  Scenario: A Deployment deleted by hand is created again
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is ready
    When the Deployment "web" is deleted
    Then the Deployments are:
      | name | image      | owner            |
      | web  | nginx:1.27 | Application/shop |
