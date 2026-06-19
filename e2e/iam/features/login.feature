Feature: Sign in
  As an IAM admin
  I want to sign in with my account
  So that I can manage users, organizations, and roles

  @login
  Scenario: Sign in with valid credentials
    Given I am on the login page
    When I sign in with my credentials
    Then I should land on the dashboard
    And I should see the dashboard statistics
