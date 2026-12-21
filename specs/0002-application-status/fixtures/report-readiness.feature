Feature: Report readiness
  An Application is ready when all its components are, and a component is
  ready when every desired replica of its Deployment is updated and
  available.

  Scenario: An Application whose components run is ready
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image      | port |
      | web    | stateless | nginx:1.27 | 80   |
      | mailer | stateless | nginx:1.27 |      |
    Then the Application "shop" is ready
    And the components of the Application "shop" are:
      | name   | ready |
      | web    | true  |
      | mailer | true  |

  Scenario: A component that can't run keeps the Application not ready
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image                         |
      | web    | stateless | nginx:1.27                    |
      | mailer | stateless | registry.invalid/mailer:0.0.0 |
    Then the Application "shop" is not ready, with the reason "ComponentsNotReady" and a message containing "mailer"
    And the Application "shop" is not reconciling
    And the Application "shop" is not stalled
    And the components of the Application "shop" are:
      | name   | ready | message               |
      | web    | true  |                       |
      | mailer | false | 0 of 1 replicas ready |

  Scenario: A component scaled to zero is ready
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | replicas |
      | web  | stateless | nginx:1.27 | 0        |
    Then the Application "shop" is ready
    And the components of the Application "shop" are:
      | name | ready |
      | web  | true  |

  Scenario: Listing Applications shows whether they are ready
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the application developer applies the Application "blog" with the components:
      | name | type      | image                       |
      | blog | stateless | registry.invalid/blog:0.0.0 |
    When the application developer lists the Applications
    Then they see:
      | name | ready |
      | blog | False |
      | shop | True  |
