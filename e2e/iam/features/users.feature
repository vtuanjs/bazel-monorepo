Feature: Users
  As a logged-in IAM admin
  I want to manage users
  So that I can control access to the system

  Background:
    Given I am logged in

  Scenario: Users page loads with table and register button
    When I navigate to the users page
    Then I should see the users page
    And I should see the register user button
    And I should see the users data
