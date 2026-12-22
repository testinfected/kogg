Feature: Remove what an Application no longer lists
  Kogg removes the Deployments and Services that no component of the
  Application needs any more, once all its components have been applied. It
  never removes a resource the Application doesn't control.

  Scenario: Removing a component removes its Deployment and its Service
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
      | api  | stateless | nginx:1.27 | 80   |
    And the Application "shop" is ready
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    Then the Deployments are:
      | name | image      |
      | web  | nginx:1.27 |
    And the Services are:
      | name | type      |
      | web  | ClusterIP |
    And the Application "shop" is ready
    And the components of the Application "shop" are:
      | name | ready |
      | web  | true  |

  @wip
  Scenario: Removing the ports of a component removes its Service
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    And the Application "shop" is ready
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then there are no Services
    And the Deployments are:
      | name | image      |
      | web  | nginx:1.27 |

  Scenario: Removing a component leaves the foreign resource of its name unchanged
    Given the Deployment "api" created without Kogg, running "nginx:1.26"
    And the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
      | api  | stateless | nginx:1.27 |
    And the Application "shop" is stalled, with the reason "ResourceConflict"
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Application "shop" is not stalled
    And the Deployments are:
      | name | image      | owner            |
      | web  | nginx:1.27 | Application/shop |
      | api  | nginx:1.26 |                  |

  Scenario: A renamed component keeps running while its new name is taken
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is ready
    And the Deployment "frontend" created without Kogg, running "nginx:1.26"
    When the application developer applies the Application "shop" with the components:
      | name     | type      | image      |
      | frontend | stateless | nginx:1.27 |
    Then the Application "shop" is stalled, with the reason "ResourceConflict"
    And the Deployments are:
      | name     | image      | owner            |
      | web      | nginx:1.27 | Application/shop |
      | frontend | nginx:1.26 |                  |

  Scenario: A renamed component replaces the old one once its new name is free
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is ready
    And the Deployment "frontend" created without Kogg, running "nginx:1.26"
    And the application developer applies the Application "shop" with the components:
      | name     | type      | image      |
      | frontend | stateless | nginx:1.27 |
    And the Application "shop" is stalled, with the reason "ResourceConflict"
    And the Deployments are:
      | name     | image      | owner            |
      | web      | nginx:1.27 | Application/shop |
      | frontend | nginx:1.26 |                  |
    When the Deployment "frontend" is deleted
    Then the Deployments are:
      | name     | image      | owner            |
      | frontend | nginx:1.27 | Application/shop |
