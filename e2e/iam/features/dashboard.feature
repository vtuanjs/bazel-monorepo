Feature: Dashboard
  As a logged-in IAM admin
  I want to see the dashboard
  So that I get an overview of users and organizations

  Background:
    Given I am logged in

  Scenario: Dashboard shows summary statistics
    When I open the dashboard
    Then I should see the total users count
    And I should see the total organizations count
